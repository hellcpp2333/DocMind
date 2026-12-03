package alioss

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// newTestClient 基于测试服务器构造客户端，不访问真实 OSS。
func newTestClient(t *testing.T, handler http.Handler) (*Client, *httptest.Server) {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return &Client{
		httpClient:      server.Client(),
		bucket:          "test-bucket",
		accessKeyID:     "test-id",
		accessKeySecret: "test-secret",
		apiEndpoint:     server.URL,
		publicEndpoint:  server.URL,
	}, server
}

func TestDownloadSuccess(t *testing.T) {
	client, _ := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("document body"))
	}))
	data, err := client.download(context.Background(), "documents/user/doc-id")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(data) != "document body" {
		t.Fatalf("body = %q, want %q", data, "document body")
	}
}

func TestDownloadNotFound(t *testing.T) {
	client, _ := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "NoSuchKey", http.StatusNotFound)
	}))
	_, err := client.download(context.Background(), "documents/user/missing")
	if err == nil {
		t.Fatal("expected error for 404")
	}
	if !strings.Contains(err.Error(), "404") {
		t.Fatalf("error should contain status, got: %v", err)
	}
}
