// Package milvus 提供 RAG 使用的进程级 Milvus HTTP 客户端。
package milvus

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"DocMind/config"
)

// Record 是写入 Milvus 的文档切片完整行。
type Record struct {
	ID          string    `json:"id"`
	UserID      string    `json:"user_id"`
	DocumentID  string    `json:"document_id"`
	ChunkID     int       `json:"chunk_id"`
	Content     string    `json:"content"`
	Source      string    `json:"source"`
	FileName    string    `json:"file_name"`
	PageNumber  int       `json:"page_number"`
	HeadingPath string    `json:"heading_path"`
	ContentHash string    `json:"content_hash"`
	Vector      []float64 `json:"vector"`
	CreatedAt   int64     `json:"created_at"`
}

// Result 包含命中的记录和向量距离。
type Result struct {
	Record   Record
	Distance float64
}

// Client 封装 Milvus REST v2 连接、认证和 Collection 配置。
type Client struct {
	httpClient *http.Client
	baseURL    string
	username   string
	password   string
	token      string
	database   string
	collection string
	dimension  int
	metricType string
	timeout    time.Duration
}

var (
	clientMu      sync.RWMutex
	defaultClient *Client
)

// NewClient 校验配置并创建带超时的 Milvus HTTP 客户端。
func NewClient(cfg config.MilvusConfig) (*Client, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	baseURL := strings.TrimRight(strings.TrimSpace(cfg.Address), "/")
	if !strings.Contains(baseURL, "://") {
		baseURL = "http://" + baseURL
	}
	if _, err := url.ParseRequestURI(baseURL); err != nil {
		return nil, fmt.Errorf("invalid milvus.address: %w", err)
	}
	return &Client{
		httpClient: &http.Client{Timeout: time.Duration(cfg.TimeoutSeconds) * time.Second},
		baseURL:    baseURL,
		username:   strings.TrimSpace(cfg.Username),
		password:   cfg.Password,
		token:      strings.TrimSpace(cfg.Token),
		database:   strings.TrimSpace(cfg.Database),
		collection: strings.TrimSpace(cfg.Collection),
		dimension:  cfg.Dimension,
		metricType: strings.ToUpper(strings.TrimSpace(cfg.MetricType)),
		timeout:    time.Duration(cfg.TimeoutSeconds) * time.Second,
	}, nil
}

// Init 创建进程级客户端并确保 Collection、索引和加载状态可用。
func Init(cfg config.MilvusConfig) error {
	client, err := NewClient(cfg)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), client.timeout)
	defer cancel()
	if err := client.EnsureCollection(ctx); err != nil {
		return err
	}
	clientMu.Lock()
	defaultClient = client
	clientMu.Unlock()
	return nil
}

// Close 释放进程级客户端引用；HTTP 连接由 net/http 管理。
func Close() error {
	clientMu.Lock()
	defaultClient = nil
	clientMu.Unlock()
	return nil
}

// GetClient 返回进程级客户端；未初始化时基于当前配置创建但不探测服务。
func GetClient() (*Client, error) {
	clientMu.RLock()
	client := defaultClient
	clientMu.RUnlock()
	if client != nil {
		return client, nil
	}
	cfg := config.GetConfig().MilvusConfig
	client, err := NewClient(cfg)
	if err != nil {
		return nil, err
	}
	clientMu.Lock()
	if defaultClient == nil {
		defaultClient = client
	}
	client = defaultClient
	clientMu.Unlock()
	return client, nil
}

// EnsureCollection 创建固定 Schema、向量索引并加载 Collection。
// 当已存在的 Collection Schema 与当前定义不匹配时，先 Drop 再重建。
func (c *Client) EnsureCollection(ctx context.Context) error {
	createPayload := map[string]interface{}{
		"collectionName": c.collection,
		"schema": map[string]interface{}{
			"autoID":             false,
			"enableDynamicField": false,
			"fields": []map[string]interface{}{
				{"fieldName": "id", "dataType": "VarChar", "isPrimary": true, "elementTypeParams": map[string]string{"max_length": "128"}},
				{"fieldName": "user_id", "dataType": "VarChar", "elementTypeParams": map[string]string{"max_length": "128"}},
				{"fieldName": "document_id", "dataType": "VarChar", "elementTypeParams": map[string]string{"max_length": "128"}},
				{"fieldName": "chunk_id", "dataType": "Int64"},
				{"fieldName": "content", "dataType": "VarChar", "elementTypeParams": map[string]string{"max_length": "65535"}},
				{"fieldName": "source", "dataType": "VarChar", "elementTypeParams": map[string]string{"max_length": "2048"}},
				{"fieldName": "file_name", "dataType": "VarChar", "elementTypeParams": map[string]string{"max_length": "512"}},
				{"fieldName": "page_number", "dataType": "Int64"},
				{"fieldName": "heading_path", "dataType": "VarChar", "elementTypeParams": map[string]string{"max_length": "2048"}},
				{"fieldName": "content_hash", "dataType": "VarChar", "elementTypeParams": map[string]string{"max_length": "128"}},
				{"fieldName": "vector", "dataType": "FloatVector", "elementTypeParams": map[string]string{"dim": fmt.Sprint(c.dimension)}},
				{"fieldName": "created_at", "dataType": "Int64"},
			},
		},
	}
	err := c.call(ctx, http.MethodPost, "/v2/vectordb/collections/create", createPayload, nil)
	if err != nil && isSchemaConflict(err.Error()) {
		if dropErr := c.call(ctx, http.MethodPost, "/v2/vectordb/collections/drop", map[string]string{"collectionName": c.collection}, nil); dropErr != nil {
			return fmt.Errorf("drop mismatched milvus collection: %w", dropErr)
		}
		if err = c.call(ctx, http.MethodPost, "/v2/vectordb/collections/create", createPayload, nil); err != nil {
			return fmt.Errorf("ensure milvus collection: %w", err)
		}
	} else if err != nil && !strings.Contains(strings.ToLower(err.Error()), "already exists") {
		return fmt.Errorf("ensure milvus collection: %w", err)
	}
	indexPayload := map[string]interface{}{
		"collectionName": c.collection,
		"indexParams":    []map[string]interface{}{{"fieldName": "vector", "indexName": "vector_index", "indexType": "AUTOINDEX", "metricType": c.metricType}},
	}
	if err := c.call(ctx, http.MethodPost, "/v2/vectordb/indexes/create", indexPayload, nil); err != nil && !strings.Contains(strings.ToLower(err.Error()), "already exists") {
		return fmt.Errorf("ensure milvus index: %w", err)
	}
	if err := c.call(ctx, http.MethodPost, "/v2/vectordb/collections/load", map[string]string{"collectionName": c.collection}, nil); err != nil {
		return fmt.Errorf("load milvus collection: %w", err)
	}
	return nil
}

// isSchemaConflict 判断错误是否为已有 Collection 参数不匹配（Milvus code 65535）。
func isSchemaConflict(msg string) bool {
	lower := strings.ToLower(msg)
	return strings.Contains(lower, "different parameters") || strings.Contains(lower, "65535")
}

// Insert 批量写入切片，写入前校验主键、归属和向量维度。
func (c *Client) Insert(ctx context.Context, records []Record) error {
	if len(records) == 0 {
		return errors.New("milvus records are empty")
	}
	for _, record := range records {
		if record.ID == "" || record.UserID == "" || record.DocumentID == "" || len(record.Vector) != c.dimension {
			return fmt.Errorf("invalid milvus record %q", record.ID)
		}
	}
	payload := map[string]interface{}{"collectionName": c.collection, "data": records}
	return c.call(ctx, http.MethodPost, "/v2/vectordb/entities/insert", payload, nil)
}

// Upsert 批量写入或覆盖切片，用于同一文档重建索引。
func (c *Client) Upsert(ctx context.Context, records []Record) error {
	if len(records) == 0 {
		return errors.New("milvus records are empty")
	}
	for _, record := range records {
		if record.ID == "" || record.UserID == "" || record.DocumentID == "" || len(record.Vector) != c.dimension {
			return fmt.Errorf("invalid milvus record %q", record.ID)
		}
	}
	payload := map[string]interface{}{"collectionName": c.collection, "data": records}
	return c.call(ctx, http.MethodPost, "/v2/vectordb/entities/upsert", payload, nil)
}

// Search 执行向量检索；过滤表达式始终包含当前用户，可选限定文档。
func (c *Client) Search(ctx context.Context, vector []float64, userID string, documentIDs []string, topK int) ([]Result, error) {
	if len(vector) != c.dimension {
		return nil, fmt.Errorf("query vector dimension %d, want %d", len(vector), c.dimension)
	}
	if topK <= 0 {
		return nil, errors.New("milvus topK must be positive")
	}
	if strings.TrimSpace(userID) == "" {
		return nil, errors.New("milvus user ID is required")
	}
	filter, err := buildFilter(userID, documentIDs)
	if err != nil {
		return nil, err
	}
	payload := map[string]interface{}{
		"collectionName": c.collection,
		"data":           [][]float64{vector},
		"annsField":      "vector",
		"limit":          topK,
		"filter":         filter,
		"outputFields":   []string{"id", "user_id", "document_id", "chunk_id", "content", "source", "file_name", "page_number", "heading_path", "content_hash", "created_at"},
	}
	var raw json.RawMessage
	if err := c.call(ctx, http.MethodPost, "/v2/vectordb/entities/search", payload, &raw); err != nil {
		return nil, fmt.Errorf("search milvus: %w", err)
	}
	return decodeSearch(raw)
}

// Exists 按用户和内容哈希查询切片，用于辅助重复检查。
func (c *Client) Exists(ctx context.Context, userID, contentHash string) (bool, error) {
	if userID == "" || contentHash == "" {
		return false, errors.New("milvus duplicate check requires user ID and content hash")
	}
	filter, err := buildFilter(userID, nil)
	if err != nil {
		return false, err
	}
	filter += " and content_hash == \"" + escapeFilterValue(contentHash) + "\""
	payload := map[string]interface{}{"collectionName": c.collection, "filter": filter, "outputFields": []string{"id"}, "limit": 1}
	var raw json.RawMessage
	if err := c.call(ctx, http.MethodPost, "/v2/vectordb/entities/query", payload, &raw); err != nil {
		return false, fmt.Errorf("query milvus: %w", err)
	}
	var rows []json.RawMessage
	if err := json.Unmarshal(raw, &rows); err != nil {
		return false, fmt.Errorf("decode milvus query: %w", err)
	}
	return len(rows) > 0, nil
}

// Delete 仅允许按用户和文档 ID 删除切片，防止跨用户误删。
func (c *Client) Delete(ctx context.Context, userID, documentID string) error {
	if userID == "" || documentID == "" {
		return errors.New("milvus delete requires user ID and document ID")
	}
	filter, err := buildFilter(userID, []string{documentID})
	if err != nil {
		return err
	}
	payload := map[string]interface{}{"collectionName": c.collection, "filter": filter}
	return c.call(ctx, http.MethodPost, "/v2/vectordb/entities/delete", payload, nil)
}

// call 统一处理请求编码、认证、响应大小、HTTP 和业务错误。
func (c *Client) call(ctx context.Context, method, endpoint string, payload interface{}, responseTarget interface{}) error {
	if ctx == nil {
		ctx = context.Background()
	}
	var body io.Reader
	if payload != nil {
		encoded, err := json.Marshal(payload)
		if err != nil {
			return fmt.Errorf("encode milvus request: %w", err)
		}
		body = bytes.NewReader(encoded)
	}
	request, err := http.NewRequestWithContext(ctx, method, c.baseURL+endpoint, body)
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/json")
	if c.token != "" {
		request.Header.Set("Authorization", "Bearer "+c.token)
	} else if c.username != "" {
		request.SetBasicAuth(c.username, c.password)
	}
	if c.database != "" {
		request.Header.Set("X-Milvus-Db-Name", c.database)
	}
	response, err := c.httpClient.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	data, readErr := io.ReadAll(io.LimitReader(response.Body, 4<<20))
	if readErr != nil {
		return readErr
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("milvus returned HTTP %s: %s", response.Status, strings.TrimSpace(string(data)))
	}
	var envelope struct {
		Code    int             `json:"code"`
		Message string          `json:"message"`
		Msg     string          `json:"msg"`
		Data    json.RawMessage `json:"data"`
	}
	if len(data) == 0 {
		return errors.New("empty milvus response")
	}
	if err := json.Unmarshal(data, &envelope); err != nil {
		return fmt.Errorf("decode milvus response: %w", err)
	}
	if envelope.Code != 0 {
		message := envelope.Message
		if message == "" {
			message = envelope.Msg
		}
		return fmt.Errorf("milvus code %d: %s", envelope.Code, message)
	}
	if responseTarget != nil {
		if err := json.Unmarshal(envelope.Data, responseTarget); err != nil {
			return fmt.Errorf("decode milvus data: %w", err)
		}
	}
	return nil
}

// buildFilter 构造强制用户过滤表达式，并对值做引号转义。?
func buildFilter(userID string, documentIDs []string) (string, error) {
	if strings.TrimSpace(userID) == "" {
		return "", errors.New("user ID is required")
	}
	filter := "user_id == \"" + escapeFilterValue(userID) + "\""
	if len(documentIDs) == 0 {
		return filter, nil
	}
	values := make([]string, 0, len(documentIDs))
	seen := make(map[string]struct{}, len(documentIDs))
	for _, id := range documentIDs {
		id = strings.TrimSpace(id)
		if id == "" {
			return "", errors.New("document ID cannot be empty")
		}
		if _, exists := seen[id]; exists {
			continue
		}
		seen[id] = struct{}{}
		values = append(values, "\""+escapeFilterValue(id)+"\"")
	}
	return filter + " and document_id in [" + strings.Join(values, ",") + "]", nil
}

// escapeFilterValue 转义反斜杠和双引号，避免过滤表达式注入。
func escapeFilterValue(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	return strings.ReplaceAll(value, `"`, `\"`)
}

// searchHit 对应 Milvus search 返回的单条候选。
type searchHit struct {
	ID       string          `json:"id"`
	Distance float64         `json:"distance"`
	Score    float64         `json:"score"`
	Entity   json.RawMessage `json:"entity"`
}

// decodeSearch 解析第一组查询结果并还原记录字段。
func decodeSearch(raw json.RawMessage) ([]Result, error) {
	var groups [][]searchHit
	if err := json.Unmarshal(raw, &groups); err != nil {
		return nil, fmt.Errorf("decode milvus search results: %w", err)
	}
	if len(groups) == 0 {
		return []Result{}, nil
	}
	results := make([]Result, 0, len(groups[0]))
	for _, hit := range groups[0] {
		record := Record{ID: hit.ID}
		if len(hit.Entity) > 0 {
			if err := json.Unmarshal(hit.Entity, &record); err != nil {
				return nil, fmt.Errorf("decode milvus search entity: %w", err)
			}
		}
		if record.ID == "" {
			record.ID = hit.ID
		}
		distance := hit.Distance
		if distance == 0 && hit.Score != 0 {
			distance = hit.Score
		}
		results = append(results, Result{Record: record, Distance: distance})
	}
	return results, nil
}
