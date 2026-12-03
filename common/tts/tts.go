// Package tts 调用百度异步语音合成接口，创建任务和查询结果分别发起请求。
package tts

import (
	"DocMind/config"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	defaultTTSVoice = 5003
	maxResponseSize = 1 << 20
	// tokenRefreshBuffer 在到期前提前刷新，避免边界请求拿到即将过期的令牌。
	tokenRefreshBuffer = 5 * time.Minute
)

// Access Token 缓存为包级共享：百度令牌有效期约 30 天，避免每次任务请求都远程换取。
var (
	tokenMu      sync.RWMutex
	cachedToken  string
	tokenExpires time.Time
)

// TTSService 封装语音合成调用，不持有任务状态；Access Token 由包级缓存管理。
type TTSService struct {
	client      *http.Client
	tokenURL    string
	createURL   string
	queryURL    string
	credentials func() (string, string)
}

// NewTTSService 创建无状态调用器，不在构造阶段获取令牌或访问远程服务。
func NewTTSService() *TTSService {
	return &TTSService{
		client:    &http.Client{Timeout: 30 * time.Second},
		tokenURL:  "https://aip.baidubce.com/oauth/2.0/token",
		createURL: "https://aip.baidubce.com/rpc/2.0/tts/v1/create",
		queryURL:  "https://aip.baidubce.com/rpc/2.0/tts/v1/query",
		credentials: func() (string, string) {
			conf := config.GetConfig()
			return strings.TrimSpace(conf.VoiceServiceConfig.VoiceServiceApiKey),
				strings.TrimSpace(conf.VoiceServiceConfig.VoiceServiceSecretKey)
		},
	}
}

// TTSRequest 是发送到百度创建接口的载荷，音色、语速和输出格式由 CreateTTS 固定设置。
type TTSRequest struct {
	Text           string `json:"text"`
	Format         string `json:"format"`
	Voice          int    `json:"voice"`
	Lang           string `json:"lang"`
	Speed          int    `json:"speed"`
	Pitch          int    `json:"pitch"`
	Volume         int    `json:"volume"`
	EnableSubtitle int    `json:"enable_subtitle"`
}

// TTSCreateResponse 仅提取创建接口的任务 ID，不表示音频已生成完成。
type TTSCreateResponse struct {
	TaskID string `json:"task_id"`
}

type upstreamError struct {
	operation string
	status    int
	code      string
	message   string
}

func (e *upstreamError) Error() string {
	switch {
	case e.code != "" && e.message != "":
		return fmt.Sprintf("%s failed: http_status=%d error_code=%s error_msg=%s", e.operation, e.status, e.code, e.message)
	case e.message != "":
		return fmt.Sprintf("%s failed: http_status=%d error_msg=%s", e.operation, e.status, e.message)
	case e.code != "":
		return fmt.Sprintf("%s failed: http_status=%d error_code=%s", e.operation, e.status, e.code)
	default:
		return fmt.Sprintf("%s failed: http_status=%d", e.operation, e.status)
	}
}

// CreateTTS 先获取 Access Token，再提交文本并返回异步任务 ID。
func (s *TTSService) CreateTTS(ctx context.Context, text string) (string, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return "", fmt.Errorf("tts text is empty")
	}

	accessToken, err := s.GetAccessToken(ctx)
	if err != nil {
		return "", err
	}

	payload := TTSRequest{
		Text:           text,
		Format:         "mp3-16k",
		Voice:          defaultTTSVoice,
		Lang:           "zh",
		Speed:          5,
		Pitch:          5,
		Volume:         5,
		EnableSubtitle: 0,
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	requestURL, err := addAccessToken(s.createURL, accessToken)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, requestURL, bytes.NewReader(bodyBytes))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return "", err
	}

	respBody, err := readResponseBody(resp)
	if err != nil {
		return "", err
	}
	if err := responseError("create tts", resp.StatusCode, respBody); err != nil {
		return "", err
	}

	var result TTSCreateResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return "", fmt.Errorf("decode create tts response: %w", err)
	}

	if result.TaskID == "" {
		return "", &upstreamError{
			operation: "create tts",
			status:    resp.StatusCode,
			message:   "response does not contain task_id",
		}
	}

	return result.TaskID, nil
}

// GetAccessToken 返回缓存的令牌；到期前 5 分钟或缓存缺失时远程换取。
// 上游响应缺少 expires_in 时不缓存，保持每次换取的历史行为。
func (s *TTSService) GetAccessToken(ctx context.Context) (string, error) {
	tokenMu.RLock()
	token := cachedToken
	expires := tokenExpires
	tokenMu.RUnlock()
	if token != "" && time.Now().Before(expires.Add(-tokenRefreshBuffer)) {
		return token, nil
	}

	fetched, expiresIn, err := s.fetchAccessToken(ctx)
	if err != nil {
		return "", err
	}
	if expiresIn > 0 {
		tokenMu.Lock()
		cachedToken = fetched
		tokenExpires = time.Now().Add(time.Duration(expiresIn * float64(time.Second)))
		tokenMu.Unlock()
	}
	return fetched, nil
}

// fetchAccessToken 使用配置中的百度凭据远程换取令牌，并解析有效期秒数。
func (s *TTSService) fetchAccessToken(ctx context.Context) (string, float64, error) {
	apiKey, secretKey := s.credentials()
	if apiKey == "" || secretKey == "" {
		return "", 0, fmt.Errorf("voice service credentials are not configured")
	}

	form := url.Values{}
	form.Set("grant_type", "client_credentials")
	form.Set("client_id", apiKey)
	form.Set("client_secret", secretKey)

	tokenURL, err := url.Parse(s.tokenURL)
	if err != nil {
		return "", 0, fmt.Errorf("parse access token endpoint: %w", err)
	}
	tokenURL.RawQuery = form.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, tokenURL.String(), nil)
	if err != nil {
		return "", 0, err
	}
	req.Header.Set("Accept", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return "", 0, fmt.Errorf("request access token: %w", err)
	}

	body, err := readResponseBody(resp)
	if err != nil {
		return "", 0, err
	}
	if err := responseError("request access token", resp.StatusCode, body); err != nil {
		return "", 0, err
	}

	var tokenResp struct {
		AccessToken string  `json:"access_token"`
		ExpiresIn   float64 `json:"expires_in"`
	}
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return "", 0, fmt.Errorf("decode access token response: %w", err)
	}
	if tokenResp.AccessToken == "" {
		return "", 0, &upstreamError{
			operation: "request access token",
			status:    resp.StatusCode,
			message:   "response does not contain access_token",
		}
	}

	return tokenResp.AccessToken, tokenResp.ExpiresIn, nil
}

// TTSTaskResult 保存成功任务的音频地址，任务未完成时可能不存在。
type TTSTaskResult struct {
	SpeechURL string `json:"speech_url,omitempty"`
}

// TTSTask 表示单个任务的状态，TaskResult 只有成功且解析到结果时才赋值。
type TTSTask struct {
	TaskID     string         `json:"task_id"`
	TaskStatus string         `json:"task_status"`
	TaskResult *TTSTaskResult `json:"task_result,omitempty"`
}

// TTSQueryResponse 是应用侧查询结果，LogID 转为字符串以兼容上游数字形式。
type TTSQueryResponse struct {
	LogID     string    `json:"log_id"`
	TasksInfo []TTSTask `json:"tasks_info"`
}

// QueryTTSFull 查询指定任务，保留任务状态，并在成功时解析音频 URL。
func (s *TTSService) QueryTTSFull(ctx context.Context, taskID string) (*TTSQueryResponse, error) {
	taskID = strings.TrimSpace(taskID)
	if taskID == "" {
		return nil, fmt.Errorf("task id is empty")
	}

	accessToken, err := s.GetAccessToken(ctx)
	if err != nil {
		return nil, err
	}

	reqBody := map[string][]string{
		"task_ids": {taskID},
	}
	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	requestURL, err := addAccessToken(s.queryURL, accessToken)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, requestURL, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}

	respBody, err := readResponseBody(resp)
	if err != nil {
		return nil, err
	}
	if err := responseError("query tts", resp.StatusCode, respBody); err != nil {
		return nil, err
	}

	// 先保留 task_result 原始 JSON，避免将尚未成功的任务结果强行解释为音频地址。
	var rawResp struct {
		LogID     json.Number `json:"log_id"`
		TasksInfo []struct {
			TaskID     string          `json:"task_id"`
			TaskStatus string          `json:"task_status"`
			TaskResult json.RawMessage `json:"task_result,omitempty"`
		} `json:"tasks_info"`
	}

	if err := json.Unmarshal(respBody, &rawResp); err != nil {
		return nil, fmt.Errorf("decode query tts response: %w", err)
	}

	result := &TTSQueryResponse{
		LogID:     rawResp.LogID.String(),
		TasksInfo: make([]TTSTask, 0, len(rawResp.TasksInfo)),
	}

	for _, t := range rawResp.TasksInfo {
		task := TTSTask{
			TaskID:     t.TaskID,
			TaskStatus: t.TaskStatus,
			TaskResult: nil, // 未完成时不构造成功结果。
		}

		if t.TaskStatus == "Success" && len(t.TaskResult) > 0 {
			var r TTSTaskResult
			if err := json.Unmarshal(t.TaskResult, &r); err != nil {
				return nil, fmt.Errorf("decode task result: %w", err)
			}
			task.TaskResult = &r
		}

		result.TasksInfo = append(result.TasksInfo, task)
	}

	return result, nil
}

func addAccessToken(endpoint, accessToken string) (string, error) {
	requestURL, err := url.Parse(endpoint)
	if err != nil {
		return "", fmt.Errorf("parse tts endpoint: %w", err)
	}
	query := requestURL.Query()
	query.Set("access_token", accessToken)
	requestURL.RawQuery = query.Encode()
	return requestURL.String(), nil
}

func readResponseBody(resp *http.Response) ([]byte, error) {
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {

		}
	}(resp.Body)

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseSize+1))
	if err != nil {
		return nil, fmt.Errorf("read tts response: %w", err)
	}
	if len(body) > maxResponseSize {
		return nil, fmt.Errorf("tts response exceeds %d bytes", maxResponseSize)
	}
	return body, nil
}

func responseError(operation string, statusCode int, body []byte) error {
	var payload struct {
		Error            string          `json:"error"`
		ErrorDescription string          `json:"error_description"`
		ErrorCode        json.RawMessage `json:"error_code"`
		ErrorMsg         string          `json:"error_msg"`
	}
	_ = json.Unmarshal(body, &payload)

	code := strings.TrimSpace(payload.Error)
	if code == "" && len(payload.ErrorCode) > 0 {
		code = strings.Trim(strings.TrimSpace(string(payload.ErrorCode)), `"`)
	}
	message := strings.TrimSpace(payload.ErrorMsg)
	if message == "" {
		message = strings.TrimSpace(payload.ErrorDescription)
	}

	if statusCode < http.StatusOK || statusCode >= http.StatusMultipleChoices || code != "" || message != "" {
		return &upstreamError{
			operation: operation,
			status:    statusCode,
			code:      code,
			message:   message,
		}
	}
	return nil
}
