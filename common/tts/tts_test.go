package tts

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCreateTTS(t *testing.T) {
	var tokenQuery map[string][]string
	var payload TTSRequest

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/token":
			if r.Method != http.MethodGet {
				t.Errorf("token method = %s, want %s", r.Method, http.MethodGet)
			}
			tokenQuery = r.URL.Query()
			writeJSON(t, w, map[string]interface{}{"access_token": "access-token"})
		case "/create":
			if got := r.URL.Query().Get("access_token"); got != "access-token" {
				t.Errorf("access token = %q, want %q", got, "access-token")
			}
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				t.Errorf("decode create payload: %v", err)
			}
			writeJSON(t, w, map[string]interface{}{"task_id": "task-1"})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	service := newTestService(server, "api+key", "secret&value")
	taskID, err := service.CreateTTS(context.Background(), "hello")
	if err != nil {
		t.Fatalf("CreateTTS() error = %v", err)
	}
	if taskID != "task-1" {
		t.Fatalf("CreateTTS() task ID = %q, want %q", taskID, "task-1")
	}
	if got := tokenQuery["client_id"]; len(got) != 1 || got[0] != "api+key" {
		t.Errorf("client_id = %q, want %q", got, "api+key")
	}
	if got := tokenQuery["client_secret"]; len(got) != 1 || got[0] != "secret&value" {
		t.Errorf("client_secret = %q, want %q", got, "secret&value")
	}
	if payload.Voice != defaultTTSVoice {
		t.Errorf("voice = %d, want %d", payload.Voice, defaultTTSVoice)
	}
	if payload.Text != "hello" {
		t.Errorf("text = %q, want %q", payload.Text, "hello")
	}
}

func TestCreateTTSTokenError(t *testing.T) {
	createCalled := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/token":
			writeJSON(t, w, map[string]interface{}{
				"error":             "invalid_client",
				"error_description": "unknown client id",
			})
		case "/create":
			createCalled = true
			http.Error(w, "unexpected create request", http.StatusInternalServerError)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	_, err := newTestService(server, "api-key", "secret-key").CreateTTS(context.Background(), "hello")
	if err == nil {
		t.Fatal("CreateTTS() error = nil, want token error")
	}
	for _, fragment := range []string{"invalid_client", "unknown client id"} {
		if !strings.Contains(err.Error(), fragment) {
			t.Errorf("CreateTTS() error = %q, want fragment %q", err, fragment)
		}
	}
	if createCalled {
		t.Error("create endpoint was called after token failure")
	}
}

func TestCreateTTSAPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/token":
			writeJSON(t, w, map[string]interface{}{"access_token": "access-token"})
		case "/create":
			writeJSON(t, w, map[string]interface{}{
				"error_code": 216201,
				"error_msg":  "voice is not available",
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	_, err := newTestService(server, "api-key", "secret-key").CreateTTS(context.Background(), "hello")
	if err == nil {
		t.Fatal("CreateTTS() error = nil, want upstream error")
	}
	for _, fragment := range []string{"216201", "voice is not available"} {
		if !strings.Contains(err.Error(), fragment) {
			t.Errorf("CreateTTS() error = %q, want fragment %q", err, fragment)
		}
	}
}

func TestQueryTTSFull(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/token":
			writeJSON(t, w, map[string]interface{}{"access_token": "access-token"})
		case "/query":
			if got := r.URL.Query().Get("access_token"); got != "access-token" {
				t.Errorf("access token = %q, want %q", got, "access-token")
			}
			var request struct {
				TaskIDs []string `json:"task_ids"`
			}
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				t.Errorf("decode query payload: %v", err)
			}
			if len(request.TaskIDs) != 1 || request.TaskIDs[0] != "task-1" {
				t.Errorf("task_ids = %v, want [task-1]", request.TaskIDs)
			}
			writeJSON(t, w, map[string]interface{}{
				"log_id": 123,
				"tasks_info": []map[string]interface{}{
					{
						"task_id":     "task-1",
						"task_status": "Success",
						"task_result": map[string]interface{}{
							"speech_url": "https://example.com/audio.mp3",
						},
					},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	result, err := newTestService(server, "api-key", "secret-key").QueryTTSFull(context.Background(), " task-1 ")
	if err != nil {
		t.Fatalf("QueryTTSFull() error = %v", err)
	}
	if len(result.TasksInfo) != 1 {
		t.Fatalf("task count = %d, want 1", len(result.TasksInfo))
	}
	if result.TasksInfo[0].TaskStatus != "Success" {
		t.Errorf("task status = %q, want %q", result.TasksInfo[0].TaskStatus, "Success")
	}
	if result.TasksInfo[0].TaskResult == nil ||
		result.TasksInfo[0].TaskResult.SpeechURL != "https://example.com/audio.mp3" {
		t.Errorf("task result = %#v, want speech URL", result.TasksInfo[0].TaskResult)
	}
}

func newTestService(server *httptest.Server, apiKey, secretKey string) *TTSService {
	return &TTSService{
		client:    server.Client(),
		tokenURL:  server.URL + "/token",
		createURL: server.URL + "/create",
		queryURL:  server.URL + "/query",
		credentials: func() (string, string) {
			return apiKey, secretKey
		},
	}
}

func writeJSON(t *testing.T, w http.ResponseWriter, value interface{}) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(value); err != nil {
		t.Errorf("encode test response: %v", err)
	}
}
