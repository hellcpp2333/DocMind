package kafka

import (
	"testing"
)

func TestEncodeDocumentPayload(t *testing.T) {
	tests := []struct {
		name      string
		username  string
		docID     string
		expectErr bool
	}{
		{name: "valid", username: "alice", docID: "abc-123", expectErr: false},
		{name: "empty username", username: "", docID: "abc-123", expectErr: true},
		{name: "empty document id", username: "alice", docID: "", expectErr: true},
		{name: "whitespace username", username: "  ", docID: "abc-123", expectErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			data, err := EncodeDocumentPayload(tc.username, tc.docID)
			if tc.expectErr && err == nil {
				t.Fatalf("expected error but got nil")
			}
			if !tc.expectErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !tc.expectErr && len(data) == 0 {
				t.Fatal("expected non-empty payload")
			}
		})
	}
}

func TestDecodeDocumentPayload(t *testing.T) {
	encoded, err := EncodeDocumentPayload("alice", "doc-1")
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	payload, err := DecodeDocumentPayload(encoded)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if payload.UserName != "alice" || payload.DocumentID != "doc-1" {
		t.Fatalf("round trip mismatch: %+v", payload)
	}
}

func TestDecodeDocumentPayloadInvalid(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "invalid json", input: "{bad"},
		{name: "empty username", input: `{"user_name":"","document_id":"x"}`},
		{name: "empty document_id", input: `{"user_name":"a","document_id":""}`},
		{name: "missing fields", input: `{}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := DecodeDocumentPayload([]byte(tc.input))
			if err == nil {
				t.Fatal("expected error but got nil")
			}
		})
	}
}
