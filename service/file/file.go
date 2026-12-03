// Package file 负责 RAG 文档上传校验、异步摄取流程编排和状态查询。
package file

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"strings"
	"time"

	"DocMind/common/alioss"
	"DocMind/common/chunker"
	"DocMind/common/documentparser"
	"DocMind/common/rag"
	"DocMind/config"
	"DocMind/dao/ragdocument"
	"DocMind/model"
	"DocMind/utils"

	"github.com/google/uuid"
)

// maxDocumentBytes 限制单文件大小；maxDocumentCount 限制单次文件数；maxTotalBytes 限制总大小。
const (
	maxDocumentBytes = int64(10 << 20)
	maxDocumentCount = 10
	maxTotalBytes    = int64(50 << 20)
)

// ingestTimeout 控制后台摄取全流程的最长执行时间。
const ingestTimeout = 15 * time.Minute

// documentPublisher 由 main.go 注入，用于向 Kafka 发布文档摄取消息；未初始化时上传会失败。
var documentPublisher interface {
	PublishDocument(ctx context.Context, username, documentID string) error
}

// SetDocumentPublisher 注入文档 Kafka 发布器；应在服务启动阶段调用一次。
func SetDocumentPublisher(p interface {
	PublishDocument(ctx context.Context, username, documentID string) error
}) {
	documentPublisher = p
}

// AcceptRagFiles 校验、去重、上传 OSS、落库 processing 并投递 Kafka 后立即返回；后台异步完成索引。
func AcceptRagFiles(username string, files []*multipart.FileHeader) ([]model.RAGDocumentInfo, error) {
	if strings.TrimSpace(username) == "" {
		return nil, fmt.Errorf("username is required")
	}
	if len(files) == 0 || len(files) > maxDocumentCount {
		return nil, fmt.Errorf("document count must be between 1 and %d", maxDocumentCount)
	}
	if documentPublisher == nil {
		return nil, errors.New("document publisher is not initialized")
	}
	contents := make([][]byte, len(files))
	contentTypes := make([]string, len(files))
	var totalBytes int64
	for i, file := range files {
		content, contentType, err := readDocument(file)
		if err != nil {
			return nil, fmt.Errorf("validate document %d: %w", i+1, err)
		}
		totalBytes += int64(len(content))
		if totalBytes > maxTotalBytes {
			return nil, fmt.Errorf("total uploaded document size exceeds %d bytes", maxTotalBytes)
		}
		contents[i], contentTypes[i] = content, contentType
	}

	results := make([]model.RAGDocumentInfo, 0, len(files))
	for i, file := range files {
		result, err := acceptDocument(username, file, contents[i], contentTypes[i])
		if err != nil {
			log.Printf("accept document %q failed: %v", file.Filename, err)
			results = append(results, model.RAGDocumentInfo{FileName: file.Filename, Status: "failed", Error: err.Error()})
			continue
		}
		results = append(results, *result)
	}
	return results, nil
}

// UploadRagFile 保留旧单文件调用入口，内部复用异步上传流程；返回首条结果状态不再等待 indexed。
func UploadRagFile(username string, file *multipart.FileHeader) (string, error) {
	results, err := AcceptRagFiles(username, []*multipart.FileHeader{file})
	if err != nil {
		return "", err
	}
	if len(results) == 0 || results[0].Status != "processing" {
		return "", fmt.Errorf("document upload failed")
	}
	return results[0].DocumentURL, nil
}

// acceptDocument 执行单文档去重、OSS 上传、落库和 Kafka 投递，不等待索引完成。
func acceptDocument(username string, file *multipart.FileHeader, content []byte, contentType string) (*model.RAGDocumentInfo, error) {
	hash := sha256.Sum256(content)
	contentHash := hex.EncodeToString(hash[:])
	existing, err := ragdocument.FindByUserAndHash(username, contentHash)
	if err == nil && existing != nil && existing.Status != "failed" {
		return nil, fmt.Errorf("duplicate document content")
	}
	if err != nil && !ragdocument.IsNotFound(err) {
		return nil, fmt.Errorf("check duplicate document: %w", err)
	}

	documentID := uuid.NewString()
	documentURL, err := alioss.DocumentURLByID(username, documentID)
	if err != nil {
		return nil, fmt.Errorf("build document URL: %w", err)
	}
	document := &model.RAGDocument{ID: documentID, UserName: username, FileName: file.Filename, Source: documentURL, ContentHash: contentHash, Status: "processing"}
	if err := ragdocument.Create(document); err != nil {
		return nil, fmt.Errorf("create document metadata: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := alioss.UploadDocumentByID(ctx, username, documentID, content, contentType); err != nil {
		if markErr := ragdocument.MarkFailed(documentID); markErr != nil {
			log.Printf("mark document %s failed after OSS upload error: %v", documentID, markErr)
		}
		return nil, fmt.Errorf("upload document to OSS: %w", err)
	}

	if err := documentPublisher.PublishDocument(ctx, username, documentID); err != nil {
		if markErr := ragdocument.MarkFailed(documentID); markErr != nil {
			log.Printf("mark document %s failed after Kafka publish error: %v", documentID, markErr)
		}
		return nil, fmt.Errorf("publish document to Kafka: %w", err)
	}
	return &model.RAGDocumentInfo{DocumentID: documentID, FileName: file.Filename, DocumentURL: documentURL, Status: "processing"}, nil
}

// IngestRagDocument 由 Kafka 消费端调用，完成 MinerU 解析、切片、Embedding 和 Milvus 写入。
func IngestRagDocument(ctx context.Context, username, documentID string) error {
	if strings.TrimSpace(username) == "" || strings.TrimSpace(documentID) == "" {
		return errors.New("username and document ID are required")
	}
	document, err := ragdocument.FindByUserAndID(username, documentID)
	if err != nil {
		if ragdocument.IsNotFound(err) {
			return fmt.Errorf("document %s not found for user %s", documentID, username)
		}
		return fmt.Errorf("query document %s: %w", documentID, err)
	}
	if document.Status != "processing" {
		// indexed 幂等跳过；failed 记录显式忽略，由用户重新上传触发新摄取。
		return nil
	}

	ctx, cancel := context.WithTimeout(ctx, ingestTimeout)
	defer cancel()
	log.Printf("ingest document %s start: file=%q", documentID, document.FileName)

	var parsed *documentparser.ParsedDocument
	if documentparser.IsPDF(document.FileName) {
		cfg := config.GetConfig()
		if cfg.MinerUConfig.Mode == "local" {
			if markErr := ragdocument.MarkFailed(documentID); markErr != nil {
				log.Printf("mark document %s failed: %v", documentID, markErr)
			}
			return errors.New("MinerU local deployment is not yet supported")
		}
		parser, err := documentparser.NewClient(cfg.MinerUConfig)
		if err != nil {
			if markErr := ragdocument.MarkFailed(documentID); markErr != nil {
				log.Printf("mark document %s failed: %v", documentID, markErr)
			}
			return fmt.Errorf("create MinerU client: %w", err)
		}
		parseURL, err := alioss.SignedDocumentURLByID(username, documentID, time.Hour)
		if err != nil {
			if markErr := ragdocument.MarkFailed(documentID); markErr != nil {
				log.Printf("mark document %s failed: %v", documentID, markErr)
			}
			return fmt.Errorf("build signed document URL: %w", err)
		}
		parsed, err = parser.Parse(ctx, document.FileName, parseURL, "")
		if err != nil {
			if markErr := ragdocument.MarkFailed(documentID); markErr != nil {
				log.Printf("mark document %s failed: %v", documentID, markErr)
			}
			return fmt.Errorf("parse document with MinerU: %w", err)
		}
	} else {
		// 非 PDF 格式直接从 OSS 下载原始字节并在内存中解析，不调用 MinerU。
		rawContent, err := alioss.DownloadDocumentByID(ctx, username, documentID)
		if err != nil {
			if markErr := ragdocument.MarkFailed(documentID); markErr != nil {
				log.Printf("mark document %s failed: %v", documentID, markErr)
			}
			return fmt.Errorf("download document from OSS: %w", err)
		}
		log.Printf("ingest document %s: downloaded %d bytes from OSS", documentID, len(rawContent))
		parsed, err = documentparser.ParseByExtension(document.FileName, rawContent, "")
		if err != nil {
			if markErr := ragdocument.MarkFailed(documentID); markErr != nil {
				log.Printf("mark document %s failed: %v", documentID, markErr)
			}
			return fmt.Errorf("parse document natively: %w", err)
		}
	}
	log.Printf("ingest document %s: parsed %d pages", documentID, len(parsed.Pages))
	cfg := config.GetConfig()
	chunkConfig := cfg.DocumentChunkConfig
	if chunkConfig.MaxCharacters == 0 {
		chunkConfig = config.DocumentChunkConfig{MaxCharacters: 1200, OverlapChars: 120, MinCharacters: 1, PreserveHeading: true}
	}
	chunks, err := chunker.Split(parsed, chunker.Input{DocumentID: documentID, FileName: document.FileName, Source: document.Source}, chunkConfig)
	if err != nil {
		if markErr := ragdocument.MarkFailed(documentID); markErr != nil {
			log.Printf("mark document %s failed: %v", documentID, markErr)
		}
		return fmt.Errorf("split document: %w", err)
	}
	log.Printf("ingest document %s: split into %d chunks, embedding and indexing", documentID, len(chunks))
	if err := rag.IndexChunks(ctx, username, documentID, document.FileName, document.Source, document.ContentHash, chunks); err != nil {
		if markErr := ragdocument.MarkFailed(documentID); markErr != nil {
			log.Printf("mark document %s failed: %v", documentID, markErr)
		}
		return fmt.Errorf("index document chunks: %w", err)
	}
	if err := ragdocument.MarkIndexed(documentID); err != nil {
		return fmt.Errorf("mark document indexed: %w", err)
	}
	log.Printf("ingest document %s done: indexed %d chunks", documentID, len(chunks))
	return nil
}

// QueryRagDocumentStatus 按用户名和文档 ID 查询摄取状态。
func QueryRagDocumentStatus(username, documentID string) (*model.RAGDocumentInfo, error) {
	if strings.TrimSpace(username) == "" || strings.TrimSpace(documentID) == "" {
		return nil, errors.New("username and document ID are required")
	}
	document, err := ragdocument.FindByUserAndID(username, documentID)
	if err != nil {
		if ragdocument.IsNotFound(err) {
			return nil, fmt.Errorf("document not found")
		}
		return nil, fmt.Errorf("query document status: %w", err)
	}
	return &model.RAGDocumentInfo{
		DocumentID:  document.ID,
		FileName:    document.FileName,
		DocumentURL: document.Source,
		Status:      document.Status,
	}, nil
}

// readDocument 读取受限大小的文件内容，并执行扩展名和文件头校验。
func readDocument(file *multipart.FileHeader) ([]byte, string, error) {
	if err := utils.ValidateFile(file); err != nil {
		return nil, "", err
	}
	if file.Size > maxDocumentBytes {
		return nil, "", fmt.Errorf("uploaded document exceeds %d bytes", maxDocumentBytes)
	}
	src, err := file.Open()
	if err != nil {
		return nil, "", fmt.Errorf("open uploaded document: %w", err)
	}
	defer src.Close()
	content, err := io.ReadAll(io.LimitReader(src, maxDocumentBytes+1))
	if err != nil {
		return nil, "", fmt.Errorf("read uploaded document: %w", err)
	}
	if int64(len(content)) > maxDocumentBytes {
		return nil, "", fmt.Errorf("uploaded document exceeds %d bytes", maxDocumentBytes)
	}
	contentType, err := utils.ValidateFileContent(file, content)
	if err != nil {
		return nil, "", err
	}
	return content, contentType, nil
}

// ListRagDocuments 返回当前用户的文档列表，limit 缺省 100、上限 200。
func ListRagDocuments(userName string, limit int) ([]model.RAGDocumentInfo, error) {
	if strings.TrimSpace(userName) == "" {
		return nil, errors.New("username is required")
	}
	if limit <= 0 {
		limit = 100
	}
	if limit > 200 {
		limit = 200
	}
	documents, err := ragdocument.GetDocumentsByUser(userName, limit)
	if err != nil {
		return nil, fmt.Errorf("query documents: %w", err)
	}
	infos := make([]model.RAGDocumentInfo, 0, len(documents))
	for i := range documents {
		infos = append(infos, model.RAGDocumentInfo{
			DocumentID:  documents[i].ID,
			FileName:    documents[i].FileName,
			DocumentURL: documents[i].Source,
			Status:      documents[i].Status,
		})
	}
	return infos, nil
}
