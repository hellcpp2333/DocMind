package milvus

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestBuildFilterAlwaysScopesUser(t *testing.T) {
	filter, err := buildFilter(`user"1`, []string{"doc-1", `doc"2`})
	if err != nil {
		t.Fatalf("buildFilter() error = %v", err)
	}
	if !strings.HasPrefix(filter, `user_id == "user\"1"`) || !strings.Contains(filter, "document_id in") {
		t.Fatalf("buildFilter() = %q", filter)
	}
}

func TestDecodeSearch(t *testing.T) {
	data, err := json.Marshal([][]searchHit{{{ID: "chunk-1", Distance: 0.2, Entity: json.RawMessage(`{"id":"chunk-1","content":"hello","user_id":"u"}`)}}})
	if err != nil {
		t.Fatal(err)
	}
	results, err := decodeSearch(data)
	if err != nil {
		t.Fatalf("decodeSearch() error = %v", err)
	}
	if len(results) != 1 || results[0].Record.Content != "hello" || results[0].Distance != 0.2 {
		t.Fatalf("decodeSearch() = %#v", results)
	}
}
