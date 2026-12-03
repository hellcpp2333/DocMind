// Package alioss 提供基于 OSS V1 签名的阿里云对象存储客户端。
package alioss

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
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

const defaultObjectPrefix = "documents"

var (
	clientMu      sync.RWMutex
	defaultClient *Client
)

// Client 表示一个 Bucket 的 OSS V1 签名客户端。
type Client struct {
	httpClient      *http.Client
	bucket          string
	accessKeyID     string
	accessKeySecret string
	apiEndpoint     string
	publicEndpoint  string
	objectKeyPrefix string
}

// NewClient 校验 OSS 配置并创建客户端，不发起网络请求。
func NewClient(cfg config.OSSConfig) (*Client, error) {
	endpoint, err := normalizeEndpoint(cfg.Endpoint)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(cfg.Bucket) == "" {
		return nil, errors.New("oss bucket is required")
	}
	if strings.TrimSpace(cfg.AccessKeyID) == "" {
		return nil, errors.New("oss accessKeyId is required")
	}
	if strings.TrimSpace(cfg.AccessKeySecret) == "" {
		return nil, errors.New("oss accessKeySecret is required")
	}

	publicEndpoint := strings.TrimSpace(cfg.PublicEndpoint)
	if publicEndpoint == "" {
		publicEndpoint = "https://" + cfg.Bucket + "." + endpoint
	}
	publicEndpoint, err = normalizePublicEndpoint(publicEndpoint)
	if err != nil {
		return nil, err
	}

	prefix := strings.Trim(cfg.ObjectPrefix, "/")
	if prefix == "" {
		prefix = defaultObjectPrefix
	}

	return &Client{
		httpClient:      &http.Client{Timeout: 30 * time.Second},
		bucket:          strings.TrimSpace(cfg.Bucket),
		accessKeyID:     strings.TrimSpace(cfg.AccessKeyID),
		accessKeySecret: strings.TrimSpace(cfg.AccessKeySecret),
		apiEndpoint:     "https://" + strings.TrimSpace(cfg.Bucket) + "." + endpoint,
		publicEndpoint:  publicEndpoint,
		objectKeyPrefix: prefix,
	}, nil
}

// Init 在配置加载后安装进程级 OSS 客户端。
func Init(cfg config.OSSConfig) error {
	client, err := NewClient(cfg)
	if err != nil {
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

// getClient 获取进程级客户端，必要时从默认配置延迟初始化。
func getClient() (*Client, error) {
	clientMu.RLock()
	client := defaultClient
	clientMu.RUnlock()
	if client != nil {
		return client, nil
	}

	// 保留启动阶段初始化，同时兼容由测试、旧启动入口或嵌入式调用方直接使用上传服务。
	clientMu.Lock()
	defer clientMu.Unlock()
	if defaultClient != nil {
		return defaultClient, nil
	}

	cfg, err := config.Load(config.DefaultPath)
	if err != nil {
		return nil, fmt.Errorf("initialize OSS from %q: %w", config.DefaultPath, err)
	}
	initializedClient, err := NewClient(cfg.OSSConfig)
	if err != nil {
		return nil, fmt.Errorf("initialize OSS client: %w", err)
	}
	defaultClient = initializedClient
	return initializedClient, nil
}

// UploadDocumentByID 按用户和文档 ID 写入独立文档对象。
func UploadDocumentByID(ctx context.Context, username, documentID string, content []byte, contentType string) error {
	client, err := getClient()
	if err != nil {
		return err
	}
	return client.upload(ctx, client.objectKeyForDocument(username, documentID), content, contentType)
}

// DocumentURLByID 返回指定文档对象的公网访问地址。
func DocumentURLByID(username, documentID string) (string, error) {
	client, err := getClient()
	if err != nil {
		return "", err
	}
	return client.objectURL(client.objectKeyForDocument(username, documentID)), nil
}

// SignedDocumentURLByID ????????????????????????????
func SignedDocumentURLByID(username, documentID string, ttl time.Duration) (string, error) {
	client, err := getClient()
	if err != nil {
		return "", err
	}
	return client.signedObjectURL(http.MethodGet, client.objectKeyForDocument(username, documentID), ttl), nil
}

// UploadDocument 保留旧接口，写入用户当前文档对象。
func UploadDocument(ctx context.Context, username string, content []byte, contentType string) error {
	client, err := getClient()
	if err != nil {
		return err
	}
	return client.upload(ctx, client.objectKey(username), content, contentType)
}

// DocumentURL 返回旧接口对应的用户当前文档地址。
func DocumentURL(username string) (string, error) {
	client, err := getClient()
	if err != nil {
		return "", err
	}
	return client.objectURL(client.objectKey(username)), nil
}

// DownloadDocumentByID 从 OSS 下载已上传的文档原始字节。
func DownloadDocumentByID(ctx context.Context, username, documentID string) ([]byte, error) {
	client, err := getClient()
	if err != nil {
		return nil, err
	}
	return client.download(ctx, client.objectKeyForDocument(username, documentID))
}

// upload 使用 OSS V1 签名执行 PUT 上传。
func (c *Client) upload(ctx context.Context, objectKey string, content []byte, contentType string) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if strings.TrimSpace(objectKey) == "" {
		return errors.New("oss object key is required")
	}
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	contentDigest := md5.Sum(content)
	contentMD5 := base64.StdEncoding.EncodeToString(contentDigest[:])
	request, err := http.NewRequestWithContext(ctx, http.MethodPut, c.apiURL(objectKey), bytes.NewReader(content))
	if err != nil {
		return fmt.Errorf("create OSS upload request: %w", err)
	}
	request.ContentLength = int64(len(content))
	request.Header.Set("Content-Type", contentType)
	request.Header.Set("Content-MD5", contentMD5)
	date := time.Now().UTC().Format(http.TimeFormat)
	request.Header.Set("Date", date)
	request.Header.Set("Authorization", c.authorization(http.MethodPut, contentMD5, contentType, date, objectKey))

	response, err := c.httpClient.Do(request)
	if err != nil {
		return fmt.Errorf("upload object %q to OSS: %w", objectKey, err)
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return c.responseError("upload", objectKey, response)
	}
	return nil
}

// exists 通过 HEAD 请求判断对象是否存在。
// download 使用 GET 请求下载对象内容，限制响应体大小。
func (c *Client) download(ctx context.Context, objectKey string) ([]byte, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	requestURL := c.apiURL(objectKey)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create download request: %w", err)
	}
	request.Header.Set("Date", time.Now().UTC().Format(http.TimeFormat))
	request.Header.Set("Authorization", c.authorization(http.MethodGet, "", "", request.Header.Get("Date"), objectKey))
	response, err := c.httpClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("download object: %w", err)
	}
	defer response.Body.Close()
	// 仅非 2xx 响应才视为错误；成功响应直接读取正文。
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return nil, c.responseError("download", objectKey, response)
	}
	return io.ReadAll(io.LimitReader(response.Body, 128<<20))
}

func (c *Client) exists(ctx context.Context, objectKey string) (bool, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodHead, c.apiURL(objectKey), nil)
	if err != nil {
		return false, fmt.Errorf("create OSS HEAD request: %w", err)
	}
	date := time.Now().UTC().Format(http.TimeFormat)
	request.Header.Set("Date", date)
	request.Header.Set("Authorization", c.authorization(http.MethodHead, "", "", date, objectKey))

	response, err := c.httpClient.Do(request)
	if err != nil {
		return false, fmt.Errorf("check object %q in OSS: %w", objectKey, err)
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusNotFound {
		return false, nil
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return false, c.responseError("check", objectKey, response)
	}
	return true, nil
}

// responseError 读取有限响应体并生成包含对象键的错误。
func (c *Client) responseError(operation, objectKey string, response *http.Response) error {
	body, readErr := io.ReadAll(io.LimitReader(response.Body, 4096))
	if readErr != nil {
		return fmt.Errorf("OSS %s object %q returned HTTP %s; read error: %w", operation, objectKey, response.Status, readErr)
	}
	return fmt.Errorf("OSS %s object %q returned HTTP %s: %s", operation, objectKey, response.Status, strings.TrimSpace(string(body)))
}

// authorization 按 OSS V1 规则生成 Authorization 头。
func (c *Client) authorization(method, contentMD5, contentType, date, objectKey string) string {
	resource := "/" + c.bucket + "/" + objectKey
	stringToSign := strings.Join([]string{method, contentMD5, contentType, date, resource}, "\n")
	hasher := hmac.New(sha1.New, []byte(c.accessKeySecret))
	_, _ = hasher.Write([]byte(stringToSign))
	signature := base64.StdEncoding.EncodeToString(hasher.Sum(nil))
	return "OSS " + c.accessKeyID + ":" + signature
}

// objectURL 拼接公网访问地址并转义对象键。
func (c *Client) objectURL(objectKey string) string {
	return strings.TrimRight(c.publicEndpoint, "/") + "/" + escapeObjectKey(objectKey)
}

// signedObjectURL ? OSS V1 Query ?????????????? AccessKeySecret?
func (c *Client) signedObjectURL(method, objectKey string, ttl time.Duration) string {
	expire := time.Now().Add(ttl).Unix()
	resource := "/" + c.bucket + "/" + objectKey
	stringToSign := strings.Join([]string{method, "", "", fmt.Sprint(expire), resource}, "\n")
	hasher := hmac.New(sha1.New, []byte(c.accessKeySecret))
	_, _ = hasher.Write([]byte(stringToSign))
	signature := url.QueryEscape(base64.StdEncoding.EncodeToString(hasher.Sum(nil)))
	return fmt.Sprintf(
		"%s?Expires=%d&OSSAccessKeyId=%s&Signature=%s",
		c.objectURL(objectKey), expire, url.QueryEscape(c.accessKeyID), signature,
	)
}

// apiURL 拼接 Bucket API 地址并转义对象键。
func (c *Client) apiURL(objectKey string) string {
	return strings.TrimRight(c.apiEndpoint, "/") + "/" + escapeObjectKey(objectKey)
}

// objectKeyForDocument 生成用户目录下的文档对象键。
func (c *Client) objectKeyForDocument(username, documentID string) string {
	userSum := sha256.Sum256([]byte(username))
	documentID = strings.TrimSpace(documentID)
	return fmt.Sprintf("%s/%s/%s", c.objectKeyPrefix, hex.EncodeToString(userSum[:]), documentID)
}

// objectKey 生成旧接口使用的用户当前文档对象键。
func (c *Client) objectKey(username string) string {
	sum := sha256.Sum256([]byte(username))
	return fmt.Sprintf("%s/%s/current", c.objectKeyPrefix, hex.EncodeToString(sum[:]))
}

// normalizeEndpoint 校验并归一化 OSS API Endpoint。
func normalizeEndpoint(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", errors.New("oss endpoint is required")
	}
	if strings.Contains(raw, "://") {
		parsed, err := url.Parse(raw)
		if err != nil || parsed.Host == "" || parsed.Path != "" && parsed.Path != "/" {
			return "", fmt.Errorf("invalid oss endpoint %q", raw)
		}
		raw = parsed.Host
	}
	raw = strings.TrimSuffix(raw, "/")
	if strings.ContainsAny(raw, "/?#") {
		return "", fmt.Errorf("invalid oss endpoint %q", raw)
	}
	return raw, nil
}

// normalizePublicEndpoint 要求公网地址必须为 HTTPS。
func normalizePublicEndpoint(raw string) (string, error) {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" || parsed.Path != "" && parsed.Path != "/" {
		return "", fmt.Errorf("invalid oss publicEndpoint %q; HTTPS URL is required", raw)
	}
	return "https://" + parsed.Host, nil
}

// escapeObjectKey 逐段转义对象键，保留目录分隔符。
func escapeObjectKey(key string) string {
	parts := strings.Split(strings.Trim(key, "/"), "/")
	for i, part := range parts {
		parts[i] = url.PathEscape(part)
	}
	return strings.Join(parts, "/")
}
