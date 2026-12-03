package tts

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// TestAccessTokenCache 验证令牌缓存：有效期内复用，过期后重新获取。
func TestAccessTokenCache(t *testing.T) {
	// 包级缓存需在每个用例前重置，避免用例间串扰。
	tokenMu.Lock()
	cachedToken = ""
	tokenExpires = time.Time{}
	// 用例结束后清空缓存，避免污染同包其他测试的令牌预期。
	t.Cleanup(func() {
		tokenMu.Lock()
		cachedToken = ""
		tokenExpires = time.Time{}
		tokenMu.Unlock()
	})
	tokenMu.Unlock()

	tokenCalls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/token":
			tokenCalls++
			writeJSON(t, w, map[string]interface{}{"access_token": "cached-token", "expires_in": 3600})
		case "/create":
			writeJSON(t, w, map[string]interface{}{"task_id": "task-cache"})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	service := newTestService(server, "key", "secret")
	for i := 0; i < 2; i++ {
		if _, err := service.CreateTTS(context.Background(), "hello"); err != nil {
			t.Fatalf("CreateTTS() call %d error = %v", i+1, err)
		}
	}
	if tokenCalls != 1 {
		t.Fatalf("token endpoint calls = %d, want 1", tokenCalls)
	}

	// 缓存过期后应重新获取。
	tokenMu.Lock()
	tokenExpires = time.Now().Add(-tokenRefreshBuffer)
	tokenMu.Unlock()
	if _, err := service.CreateTTS(context.Background(), "hello"); err != nil {
		t.Fatalf("CreateTTS() after expiry error = %v", err)
	}
	if tokenCalls != 2 {
		t.Fatalf("token endpoint calls after expiry = %d, want 2", tokenCalls)
	}
}
