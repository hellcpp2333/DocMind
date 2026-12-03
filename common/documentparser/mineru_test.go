package documentparser

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"DocMind/config"
)

func TestParseArchiveExtractsMarkdown(t *testing.T) {
	var buffer bytes.Buffer
	archive := zip.NewWriter(&buffer)
	entry, err := archive.Create("pages/1.md")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := entry.Write([]byte("# Heading\n\ncontent")); err != nil {
		t.Fatal(err)
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	parsed, err := parseArchive(buffer.Bytes(), "text/markdown")
	if err != nil {
		t.Fatalf("parseArchive() error = %v", err)
	}
	if parsed.Text != "# Heading\n\ncontent" || len(parsed.Pages) != 1 {
		t.Fatalf("parsed = %#v", parsed)
	}
}

func TestParseArchiveRejectsInvalidArchive(t *testing.T) {
	if _, err := parseArchive([]byte("not a zip"), "text/plain"); err == nil {
		t.Fatal("parseArchive() error = nil")
	}
}

func TestParseSubmitsDocumentURL(t *testing.T) {
	var request struct {
		Files []struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"files"`
	}
	var resultURL string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v4/extract/task/batch":
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				t.Errorf("decode request: %v", err)
			}
			if r.Header.Get("Authorization") == "" {
				t.Error("Authorization header is empty")
			}
			_, _ = w.Write([]byte(`{"code":0,"msg":"success","data":{"batch_id":"batch-1"}}`))
		case "/api/v4/extract-results/batch/batch-1":
			_, _ = w.Write([]byte(`{"code":0,"msg":"success","data":{"extract_result":[{"file_name":"a.md","state":"done","full_zip_url":"` + resultURL + `"}]}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	var archiveBuffer bytes.Buffer
	archive := zip.NewWriter(&archiveBuffer)
	entry, err := archive.Create("pages/1.md")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := entry.Write([]byte("content")); err != nil {
		t.Fatal(err)
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	resultServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(archiveBuffer.Bytes())
	}))
	defer resultServer.Close()
	resultURL = resultServer.URL

	client, err := NewClient(config.MinerUConfig{
		BaseURL: server.URL, APIToken: "token",
		RequestTimeoutSeconds: 1, TaskTimeoutSeconds: 1, PollIntervalSeconds: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := client.Parse(context.Background(), "a.md", "https://example.com/a.md", "text/markdown")
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if parsed.Text != "content" {
		t.Fatalf("parsed.Text = %q", parsed.Text)
	}
	if len(request.Files) != 1 || request.Files[0].Name != "a.md" || request.Files[0].URL != "https://example.com/a.md" {
		t.Fatalf("request = %#v", request)
	}
}
