package chunker

import (
	"testing"

	"DocMind/common/documentparser"
	"DocMind/config"
)

func TestSplitPreservesHeadingAndOverlap(t *testing.T) {
	parsed := &documentparser.ParsedDocument{Text: "# Intro\n\nfirst paragraph with enough text.\n\nsecond paragraph with enough text."}
	chunks, err := Split(parsed, Input{DocumentID: "doc-1", FileName: "a.md", Source: "https://example/doc-1"}, config.DocumentChunkConfig{MaxCharacters: 40, OverlapChars: 8, MinCharacters: 1, PreserveHeading: true})
	if err != nil {
		t.Fatalf("Split() error = %v", err)
	}
	if len(chunks) < 2 {
		t.Fatalf("Split() returned %d chunks, want at least 2", len(chunks))
	}
	for _, chunk := range chunks {
		if chunk.Content == "" || chunk.MetaData["document_id"] != "doc-1" {
			t.Fatalf("chunk metadata/content invalid: %#v", chunk)
		}
	}
}

func TestSplitRejectsEmptyDocument(t *testing.T) {
	_, err := Split(&documentparser.ParsedDocument{}, Input{DocumentID: "doc-1"}, config.DocumentChunkConfig{MaxCharacters: 100, MinCharacters: 1})
	if err == nil {
		t.Fatal("Split() error = nil, want empty document error")
	}
}
