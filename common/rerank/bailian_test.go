package rerank

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"DocMind/config"
)

func TestRerankValidatesIndexes(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"output":{"results":[{"index":1,"relevance_score":0.9},{"index":0,"relevance_score":0.1}]}}`))
	}))
	defer server.Close()
	client, err := NewClient(config.RAGRerankConfig{Enabled: true, BaseURL: server.URL, APIKey: "test-key", Model: "rerank", CandidateTopK: 2, TopN: 1, TimeoutSeconds: 2, MaxRetries: 0, FailurePolicy: "returnError"})
	if err != nil {
		t.Fatal(err)
	}
	results, err := client.Rerank(context.Background(), "query", []Candidate{{Index: 0, Text: "first"}, {Index: 1, Text: "second"}}, 1)
	if err != nil {
		t.Fatalf("Rerank() error = %v", err)
	}
	if len(results) != 1 || results[0].Index != 1 {
		t.Fatalf("results = %#v", results)
	}
}
