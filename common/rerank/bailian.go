// Package rerank 调用百炼 Rerank 服务对 Milvus 候选切片精排。
package rerank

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
	"time"

	"DocMind/config"
)

// Candidate 表示待重排的候选切片及其原始下标。
type Candidate struct {
	Index int
	Text  string
}

// Ranked 表示重排后的候选下标和相关度分数。
type Ranked struct {
	Index          int
	RelevanceScore float64
}

// Client 封装百炼 Rerank API 的认证、模型和重试配置。
type Client struct {
	httpClient *http.Client
	baseURL    string
	apiKey     string
	model      string
	maxRetries int
}

// requestBody 是百炼 Rerank 请求体。
type requestBody struct {
	Model      string `json:"model"`
	Input      input  `json:"input"`
	Parameters struct {
		TopN            int  `json:"top_n"`
		ReturnDocuments bool `json:"return_documents"`
	} `json:"parameters"`
}

// input 包含查询语句和候选文档列表。
type input struct {
	Query     string   `json:"query"`
	Documents []string `json:"documents"`
}

// responseBody 是百炼 Rerank 响应体。
type responseBody struct {
	Output struct {
		Results []struct {
			Index          int     `json:"index"`
			RelevanceScore float64 `json:"relevance_score"`
		} `json:"results"`
	} `json:"output"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// NewClient 校验配置并创建带超时的重排客户端。
func NewClient(cfg config.RAGRerankConfig) (*Client, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if !cfg.Enabled {
		return nil, errors.New("rerank is disabled")
	}
	baseURL := strings.TrimSpace(cfg.BaseURL)
	if _, err := url.ParseRequestURI(baseURL); err != nil {
		return nil, fmt.Errorf("invalid ragRerank.baseUrl: %w", err)
	}
	return &Client{
		httpClient: &http.Client{Timeout: time.Duration(cfg.TimeoutSeconds) * time.Second},
		baseURL:    baseURL,
		apiKey:     strings.TrimSpace(cfg.APIKey),
		model:      strings.TrimSpace(cfg.Model),
		maxRetries: cfg.MaxRetries,
	}, nil
}

// Rerank 提交候选切片，校验返回下标和重复项，并截取 TopN。
func (c *Client) Rerank(ctx context.Context, query string, candidates []Candidate, topN int) ([]Ranked, error) {
	if c == nil || c.httpClient == nil {
		return nil, errors.New("rerank client is not initialized")
	}
	if strings.TrimSpace(query) == "" {
		return nil, errors.New("rerank query is empty")
	}
	if len(candidates) == 0 {
		return []Ranked{}, nil
	}
	if topN <= 0 || topN > len(candidates) {
		topN = len(candidates)
	}
	documents := make([]string, len(candidates))
	for i, candidate := range candidates {
		if strings.TrimSpace(candidate.Text) == "" {
			return nil, fmt.Errorf("rerank candidate %d is empty", i)
		}
		documents[i] = candidate.Text
	}
	body := requestBody{Model: c.model, Input: input{Query: query, Documents: documents}}
	body.Parameters.TopN = topN
	body.Parameters.ReturnDocuments = false
	encoded, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("encode rerank request: %w", err)
	}
	var lastErr error
	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		result, retry, requestErr := c.request(ctx, encoded)
		if requestErr == nil {
			if len(result.Output.Results) == 0 {
				return nil, errors.New("rerank response contains no results")
			}
			seen := make(map[int]struct{}, len(result.Output.Results))
			ranked := make([]Ranked, 0, topN)
			for _, item := range result.Output.Results {
				if item.Index < 0 || item.Index >= len(candidates) {
					return nil, fmt.Errorf("rerank returned invalid index %d", item.Index)
				}
				if _, exists := seen[item.Index]; exists {
					return nil, fmt.Errorf("rerank returned duplicate index %d", item.Index)
				}
				seen[item.Index] = struct{}{}
				ranked = append(ranked, Ranked{Index: item.Index, RelevanceScore: item.RelevanceScore})
				if len(ranked) == topN {
					break
				}
			}
			return ranked, nil
		}
		lastErr = requestErr
		if !retry || attempt == c.maxRetries {
			break
		}
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("rerank canceled: %w", ctx.Err())
		case <-time.After(time.Duration(attempt+1) * 200 * time.Millisecond):
		}
	}
	return nil, lastErr
}

// request 执行一次 HTTP 调用；429/5xx 可重试，其他错误直接返回。
func (c *Client) request(ctx context.Context, encoded []byte) (*responseBody, bool, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL, bytes.NewReader(encoded))
	if err != nil {
		return nil, false, err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer "+c.apiKey)
	response, err := c.httpClient.Do(request)
	if err != nil {
		return nil, false, err
	}
	defer response.Body.Close()
	data, readErr := io.ReadAll(io.LimitReader(response.Body, 2<<20))
	if readErr != nil {
		return nil, false, readErr
	}
	if response.StatusCode == http.StatusTooManyRequests || response.StatusCode >= 500 {
		return nil, true, fmt.Errorf("rerank returned HTTP %s", response.Status)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, false, fmt.Errorf("rerank returned HTTP %s", response.Status)
	}
	var result responseBody
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, false, fmt.Errorf("decode rerank response: %w", err)
	}
	if result.Code != "" {
		return nil, false, fmt.Errorf("rerank error %s: %s", result.Code, result.Message)
	}
	return &result, false, nil
}
