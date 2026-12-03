package utils

import (
	"mime/multipart"
	"strings"
	"testing"
)

func TestValidateFileContentSupportsConfiguredTextFormats(t *testing.T) {
	for _, item := range []struct{ name, body string }{
		{"notes.txt", "plain text"},
		{"notes.md", "# heading"},
		{"data.csv", "a,b\n1,2"},
		{"page.html", "<!doctype html><html></html>"},
	} {
		header := &multipart.FileHeader{Filename: item.name, Size: int64(len(item.body))}
		if _, err := ValidateFileContent(header, []byte(item.body)); err != nil {
			t.Errorf("ValidateFileContent(%q) error = %v", item.name, err)
		}
	}
}

func TestValidateFileRejectsUnsupportedExtension(t *testing.T) {
	header := &multipart.FileHeader{Filename: "run.exe", Size: 4}
	if err := ValidateFile(header); err == nil {
		t.Fatal("ValidateFile() error = nil, want unsupported extension error")
	}
	if strings.TrimSpace(header.Filename) == "" {
		t.Fatal("test filename unexpectedly empty")
	}
}
