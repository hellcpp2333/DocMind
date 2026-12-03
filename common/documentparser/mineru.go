// Package documentparser 通过 MinerU 解析用户上传文档，并归一化为内部文档模型。
package documentparser

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"sort"
	"strings"
	"time"

	"DocMind/config"
)

// ParsedPage 表示解析结果中的单页文本。
type ParsedPage struct {
	PageNumber int
	Content    string
}

// ParsedDocument 是 MinerU 结果归一化后的文档模型。
type ParsedDocument struct {
	ContentType string
	Text        string
	Pages       []ParsedPage
	Metadata    map[string]string
}

// Client 封装 MinerU 批量解析接口，持有超时和轮询配置。
type Client struct {
	httpClient *http.Client
	baseURL    string
	apiToken   string
	requestTO  time.Duration
	taskTO     time.Duration
	pollEvery  time.Duration
}

// batchRequest 是创建批量解析任务的请求体。
type batchRequest struct {
	Files []batchFile `json:"files"`
}

// batchFile 描述待解析文件的服务端标识。
type batchFile struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

// batchResponse 返回批量任务 ID 和预签名上传地址。
type batchResponse struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data struct {
		BatchID string `json:"batch_id"`
	} `json:"data"`
}

// statusResponse 表示批量任务查询结果。
type statusResponse struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data struct {
		ExtractResult []extractResult `json:"extract_result"`
	} `json:"data"`
}

// extractResult 表示单个文件的解析状态和结果地址。
type extractResult struct {
	FileName   string `json:"file_name"`
	State      string `json:"state"`
	FullZipURL string `json:"full_zip_url"`
	ErrMsg     string `json:"err_msg"`
}

// NewClient 根据配置创建 MinerU 客户端，只做参数校验不发起网络请求。
func NewClient(cfg config.MinerUConfig) (*Client, error) {
	baseURL := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if baseURL == "" || strings.TrimSpace(cfg.APIToken) == "" {
		return nil, errors.New("mineru baseUrl and apiToken are required")
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if _, err := url.ParseRequestURI(baseURL); err != nil {
		return nil, fmt.Errorf("invalid mineru baseUrl: %w", err)
	}
	return &Client{
		httpClient: &http.Client{},
		baseURL:    baseURL,
		apiToken:   strings.TrimSpace(cfg.APIToken),
		requestTO:  time.Duration(cfg.RequestTimeoutSeconds) * time.Second,
		taskTO:     time.Duration(cfg.TaskTimeoutSeconds) * time.Second,
		pollEvery:  time.Duration(cfg.PollIntervalSeconds) * time.Second,
	}, nil
}

// Parse 创建任务、上传原文、轮询结果并提取 Markdown/TXT 正文。?
func (c *Client) Parse(ctx context.Context, filename, documentURL, contentType string) (*ParsedDocument, error) {
	if c == nil || c.httpClient == nil {
		return nil, errors.New("mineru client is not initialized")
	}
	if strings.TrimSpace(filename) == "" {
		return nil, errors.New("document name is required")
	}
	if strings.TrimSpace(documentURL) == "" {
		return nil, errors.New("document URL is required")
	}
	if _, err := url.ParseRequestURI(documentURL); err != nil {
		return nil, fmt.Errorf("invalid document URL: %w", err)
	}
	if ctx == nil {
		ctx = context.Background()
	}

	requestCtx, cancel := context.WithTimeout(ctx, c.requestTO)
	defer cancel()
	batch, err := c.createBatch(requestCtx, filename, documentURL)
	if err != nil {
		return nil, err
	}
	taskCtx, taskCancel := context.WithTimeout(ctx, c.taskTO)
	defer taskCancel()
	zipURL, err := c.waitForResult(taskCtx, batch.Data.BatchID, filename)
	if err != nil {
		return nil, err
	}
	archiveContent, err := c.download(taskCtx, zipURL)
	if err != nil {
		return nil, err
	}
	return parseArchive(archiveContent, contentType)
}

// createBatch 向 MinerU 申请批量任务和文件上传地址。
func (c *Client) createBatch(ctx context.Context, filename, documentURL string) (*batchResponse, error) {
	body, err := json.Marshal(batchRequest{Files: []batchFile{{Name: filename, URL: documentURL}}})
	if err != nil {
		return nil, fmt.Errorf("encode MinerU request: %w", err)
	}
	response, err := c.do(ctx, http.MethodPost, c.baseURL+"/api/v4/extract/task/batch", bytes.NewReader(body), "application/json", true)
	if err != nil {
		return nil, fmt.Errorf("create MinerU task: %w", err)
	}
	defer response.Body.Close()
	var result batchResponse
	if err := decodeResponse(response, &result); err != nil {
		return nil, fmt.Errorf("decode MinerU task response: %w", err)
	}
	if result.Code != 0 || strings.TrimSpace(result.Data.BatchID) == "" {
		return nil, fmt.Errorf("MinerU task rejected: code=%d message=%s", result.Code, result.Msg)
	}
	return &result, nil
}

// waitForResult 在任务超时前轮询解析状态，仅成功或失败状态会返回。
func (c *Client) waitForResult(ctx context.Context, batchID, filename string) (string, error) {
	ticker := time.NewTicker(c.pollEvery)
	defer ticker.Stop()
	for {
		result, err := c.getStatus(ctx, batchID)
		if err != nil {
			return "", err
		}
		for _, item := range result.Data.ExtractResult {
			if item.FileName != "" && item.FileName != filename {
				continue
			}
			switch strings.ToLower(strings.TrimSpace(item.State)) {
			case "done", "success", "completed":
				if item.FullZipURL == "" {
					return "", errors.New("MinerU completed without result URL")
				}
				return item.FullZipURL, nil
			case "failed", "error":
				return "", fmt.Errorf("MinerU parsing failed: %s", item.ErrMsg)
			}
		}
		select {
		case <-ctx.Done():
			return "", fmt.Errorf("wait for MinerU result: %w", ctx.Err())
		case <-ticker.C:
		}
	}
}

// getStatus 查询批量任务状态并校验业务响应码。
func (c *Client) getStatus(ctx context.Context, batchID string) (*statusResponse, error) {
	response, err := c.do(ctx, http.MethodGet, c.baseURL+"/api/v4/extract-results/batch/"+url.PathEscape(batchID), nil, "", true)
	if err != nil {
		return nil, fmt.Errorf("query MinerU task: %w", err)
	}
	defer response.Body.Close()
	var result statusResponse
	if err := decodeResponse(response, &result); err != nil {
		return nil, fmt.Errorf("decode MinerU status response: %w", err)
	}
	if result.Code != 0 {
		return nil, fmt.Errorf("MinerU status failed: code=%d message=%s", result.Code, result.Msg)
	}
	return &result, nil
}

// download 下载解析结果 ZIP，并限制响应体大小。
func (c *Client) download(ctx context.Context, resultURL string) ([]byte, error) {
	response, err := c.do(ctx, http.MethodGet, resultURL, nil, "", false)
	if err != nil {
		return nil, fmt.Errorf("download MinerU result: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("MinerU result returned HTTP %s", response.Status)
	}
	content, err := io.ReadAll(io.LimitReader(response.Body, 128<<20))
	if err != nil {
		return nil, fmt.Errorf("read MinerU result: %w", err)
	}
	return content, nil
}

// do 执行 HTTP 请求；认证请求只添加 Token，不将 Token 写入错误或日志。
func (c *Client) do(ctx context.Context, method, rawURL string, body io.Reader, contentType string, authenticated bool) (*http.Response, error) {
	request, err := http.NewRequestWithContext(ctx, method, rawURL, body)
	if err != nil {
		return nil, err
	}
	if contentType != "" {
		request.Header.Set("Content-Type", contentType)
	}
	if authenticated {
		request.Header.Set("Authorization", "Bearer "+c.apiToken)
	}
	response, err := c.httpClient.Do(request)
	if err != nil {
		return nil, err
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		response.Body.Close()
		return nil, fmt.Errorf("HTTP %s", response.Status)
	}
	return response, nil
}

// decodeResponse 限制响应大小并解码为指定结构。
func decodeResponse(response *http.Response, target interface{}) error {
	if response == nil || response.Body == nil {
		return errors.New("empty MinerU response")
	}
	decoder := json.NewDecoder(io.LimitReader(response.Body, 1<<20))
	if err := decoder.Decode(target); err != nil {
		return err
	}
	return nil
}

// parseArchive 从结果 ZIP 中提取文本文件并合并为文档正文。
func parseArchive(content []byte, contentType string) (*ParsedDocument, error) {
	reader, err := zip.NewReader(bytes.NewReader(content), int64(len(content)))
	if err != nil {
		return nil, fmt.Errorf("open MinerU result archive: %w", err)
	}
	files := make([]*zip.File, 0)
	for _, file := range reader.File {
		if file.FileInfo().IsDir() {
			continue
		}
		ext := strings.ToLower(path.Ext(file.Name))
		if ext == ".md" || ext == ".markdown" || ext == ".txt" {
			files = append(files, file)
		}
	}
	if len(files) == 0 {
		return nil, errors.New("MinerU result contains no text document")
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Name < files[j].Name })
	var text strings.Builder
	for _, file := range files {
		entry, err := file.Open()
		if err != nil {
			return nil, fmt.Errorf("open MinerU text result: %w", err)
		}
		part, readErr := io.ReadAll(io.LimitReader(entry, 32<<20))
		closeErr := entry.Close()
		if readErr != nil {
			return nil, fmt.Errorf("read MinerU text result: %w", readErr)
		}
		if closeErr != nil {
			return nil, fmt.Errorf("close MinerU text result: %w", closeErr)
		}
		if text.Len() > 0 {
			text.WriteString("\n\n")
		}
		text.Write(part)
	}
	result := strings.TrimSpace(text.String())
	if result == "" {
		return nil, errors.New("MinerU result text is empty")
	}
	return &ParsedDocument{
		ContentType: contentType,
		Text:        result,
		Pages:       []ParsedPage{{PageNumber: 1, Content: result}},
		Metadata:    map[string]string{},
	}, nil
}
