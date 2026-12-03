// Package rag 基于 Milvus 实现用户文档切片索引、召回和重排。
package rag

import (
	"context"
	"fmt"
	"strings"
	"time"

	"DocMind/common/milvus"
	"DocMind/common/rerank"
	"DocMind/config"
	"DocMind/dao/ragdocument"

	embeddingArk "github.com/cloudwego/eino-ext/components/embedding/ark"
	"github.com/cloudwego/eino/components/embedding"
	"github.com/cloudwego/eino/schema"
)

// RAGQuery 组合 Embedding、Milvus 和可选 Rerank 客户端。
type RAGQuery struct {
	embedding   embedding.Embedder
	milvus      *milvus.Client
	reranker    *rerank.Client
	config      config.Config
	username    string
	documentIDs []string
}

// IndexChunks 批量生成切片向量并写入 Milvus，任一切片失败则整体失败。
func IndexChunks(ctx context.Context, username, documentID, fileName, source, contentHash string, chunks []*schema.Document) error {
	if strings.TrimSpace(username) == "" || strings.TrimSpace(documentID) == "" {
		return fmt.Errorf("username and document ID are required")
	}
	if len(chunks) == 0 {
		return fmt.Errorf("document chunks are empty")
	}
	cfg := config.GetConfig()
	embedder, err := newEmbedder(ctx, cfg)
	if err != nil {
		return err
	}
	texts := make([]string, len(chunks))
	for i, chunk := range chunks {
		if chunk == nil || strings.TrimSpace(chunk.Content) == "" {
			return fmt.Errorf("document chunk %d is empty", i)
		}
		texts[i] = chunk.Content
	}
	vectors, err := embedder.EmbedStrings(ctx, texts)
	if err != nil {
		return fmt.Errorf("embed document chunks: %w", err)
	}
	if len(vectors) != len(chunks) {
		return fmt.Errorf("embedding result count %d does not match chunk count %d", len(vectors), len(chunks))
	}
	client, err := milvus.GetClient()
	if err != nil {
		return fmt.Errorf("get Milvus client: %w", err)
	}
	records := make([]milvus.Record, 0, len(chunks))
	createdAt := time.Now().Unix()
	for i, chunk := range chunks {
		if len(vectors[i]) != cfg.RagModelConfig.RagDimension {
			return fmt.Errorf("embedding dimension %d does not match configured dimension %d", len(vectors[i]), cfg.RagModelConfig.RagDimension)
		}
		record := milvus.Record{
			ID: chunk.ID, UserID: username, DocumentID: documentID, ChunkID: i,
			Content: chunk.Content, Source: source, FileName: fileName,
			ContentHash: contentHash, Vector: vectors[i], CreatedAt: createdAt,
		}
		if value, ok := chunk.MetaData["page_number"].(int); ok {
			record.PageNumber = value
		}
		if value, ok := chunk.MetaData["heading_path"].(string); ok {
			record.HeadingPath = value
		}
		records = append(records, record)
	}
	if err := client.Upsert(ctx, records); err != nil {
		return fmt.Errorf("write document chunks to Milvus: %w", err)
	}
	return nil
}

// NewRAGQuery 校验文档归属并创建当前用户范围的检索器。
func NewRAGQuery(ctx context.Context, username string, documentIDs ...[]string) (*RAGQuery, error) {
	if strings.TrimSpace(username) == "" {
		return nil, fmt.Errorf("username is required")
	}
	cfg := config.GetConfig()
	ids := []string{}
	if len(documentIDs) > 0 {
		ids = append(ids, documentIDs[0]...)
	}
	if len(ids) > 0 {
		count, err := ragdocument.CountByIDs(username, ids)
		if err != nil {
			return nil, fmt.Errorf("validate document scope: %w", err)
		}
		if count != int64(uniqueCount(ids)) {
			return nil, fmt.Errorf("one or more documents do not belong to user")
		}
	}
	embedder, err := newEmbedder(ctx, cfg)
	if err != nil {
		return nil, err
	}
	client, err := milvus.GetClient()
	if err != nil {
		return nil, fmt.Errorf("get Milvus client: %w", err)
	}
	query := &RAGQuery{embedding: embedder, milvus: client, config: *cfg, username: username, documentIDs: ids}
	if cfg.RAGRerankConfig.Enabled {
		query.reranker, err = rerank.NewClient(cfg.RAGRerankConfig)
		if err != nil {
			return nil, fmt.Errorf("create rerank client: %w", err)
		}
	}
	return query, nil
}

// RetrieveDocuments 先做 Milvus 召回，再按配置执行百炼精排。
func (r *RAGQuery) RetrieveDocuments(ctx context.Context, query string) ([]*schema.Document, error) {
	if r == nil || r.embedding == nil || r.milvus == nil {
		return nil, fmt.Errorf("RAG query is not initialized")
	}
	if strings.TrimSpace(query) == "" {
		return nil, fmt.Errorf("query is empty")
	}
	vectors, err := r.embedding.EmbedStrings(ctx, []string{query})
	if err != nil {
		return nil, fmt.Errorf("embed query: %w", err)
	}
	if len(vectors) != 1 {
		return nil, fmt.Errorf("embedding query returned %d vectors", len(vectors))
	}
	results, err := r.milvus.Search(ctx, vectors[0], r.username, r.documentIDs, r.config.MilvusConfig.CandidateTopK)
	if err != nil {
		return nil, fmt.Errorf("retrieve from Milvus: %w", err)
	}
	docs := make([]*schema.Document, 0, len(results))
	for _, result := range results {
		doc := &schema.Document{ID: result.Record.ID, Content: result.Record.Content, MetaData: map[string]any{
			"user_id": result.Record.UserID, "document_id": result.Record.DocumentID, "source": result.Record.Source,
			"file_name": result.Record.FileName, "chunk_id": result.Record.ChunkID, "page_number": result.Record.PageNumber,
			"heading_path": result.Record.HeadingPath, "distance": result.Distance,
		}}
		docs = append(docs, doc)
	}
	if len(docs) == 0 || r.reranker == nil {
		return limitDocuments(docs, r.config.MilvusConfig.TopN), nil
	}
	candidates := make([]rerank.Candidate, len(docs))
	for i, doc := range docs {
		candidates[i] = rerank.Candidate{Index: i, Text: doc.Content}
	}
	ranked, err := r.reranker.Rerank(ctx, query, candidates, r.config.RAGRerankConfig.TopN)
	if err != nil {
		if r.config.RAGRerankConfig.FailurePolicy == "useVectorResults" {
			return limitDocuments(docs, r.config.RAGRerankConfig.TopN), nil
		}
		return nil, fmt.Errorf("rerank documents: %w", err)
	}
	ordered := make([]*schema.Document, 0, len(ranked))
	for _, item := range ranked {
		if item.Index < 0 || item.Index >= len(docs) {
			return nil, fmt.Errorf("rerank index %d is out of range", item.Index)
		}
		ordered = append(ordered, docs[item.Index])
	}
	return limitDocuments(ordered, r.config.RAGRerankConfig.TopN), nil
}

// BuildRAGPrompt 将 TopN 切片和用户问题拼接为 RAG 提示词。
func BuildRAGPrompt(query string, docs []*schema.Document) string {
	if len(docs) == 0 {
		return query
	}
	var contextText strings.Builder
	for i, doc := range docs {
		if doc == nil || strings.TrimSpace(doc.Content) == "" {
			continue
		}
		_, err := fmt.Fprintf(&contextText, "[片段 %d]: %s\n\n", i+1, doc.Content)
		if err != nil {
			return ""
		}
	}
	if contextText.Len() == 0 {
		return query
	}
	return fmt.Sprintf("基于以下参考文档回答用户的问题。如果文档中没有相关信息，请说明无法找到相关信息。\n\n参考文档：\n%s\n\n用户问题：%s\n\n请提供准确、完整的回答。", contextText.String(), query)
}

// newEmbedder 使用现有 Ark Embedding 组件创建向量生成器。
func newEmbedder(ctx context.Context, cfg *config.Config) (embedding.Embedder, error) {
	if cfg == nil {
		return nil, fmt.Errorf("configuration is nil")
	}
	embedder, err := embeddingArk.NewEmbedder(ctx, &embeddingArk.EmbeddingConfig{BaseURL: cfg.RagModelConfig.RagBaseUrl, APIKey: cfg.RagModelConfig.RagAPIKey, Model: cfg.RagModelConfig.RagEmbeddingModel})
	if err != nil {
		return nil, fmt.Errorf("create embedder: %w", err)
	}
	return embedder, nil
}

// uniqueCount 统计去重后的文档 ID 数量，用于归属校验。
func uniqueCount(ids []string) int {
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		seen[strings.TrimSpace(id)] = struct{}{}
	}
	return len(seen)
}

// limitDocuments 按配置截取最终进入提示词的切片数量。
func limitDocuments(docs []*schema.Document, limit int) []*schema.Document {
	if limit <= 0 || len(docs) <= limit {
		return docs
	}
	return docs[:limit]
}
