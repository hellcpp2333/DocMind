// Package chunker 将解析后的 Markdown 文本切分为可检索、可嵌入的文档片段。
package chunker

import (
	"fmt"
	"strings"
	"unicode"

	"DocMind/common/documentparser"
	"DocMind/config"

	"github.com/cloudwego/eino/schema"
)

// Input 携带切片需要保留的文档身份和来源信息。
type Input struct {
	DocumentID string
	FileName   string
	Source     string
}

// Split 按标题和空行拆分段落，再按配置合并、截断并生成稳定切片 ID。
func Split(parsed *documentparser.ParsedDocument, input Input, cfg config.DocumentChunkConfig) ([]*schema.Document, error) {
	if parsed == nil || strings.TrimSpace(parsed.Text) == "" {
		return nil, fmt.Errorf("parsed document is empty")
	}
	if strings.TrimSpace(input.DocumentID) == "" {
		return nil, fmt.Errorf("document ID is required")
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	paragraphs := make([]string, 0)
	current := make([]string, 0)
	flush := func() {
		text := strings.TrimSpace(strings.Join(current, "\n"))
		if text != "" {
			paragraphs = append(paragraphs, text)
		}
		current = current[:0]
	}
	for _, line := range strings.Split(strings.ReplaceAll(parsed.Text, "\r\n", "\n"), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			flush()
			continue
		}
		current = append(current, line)
	}
	flush()
	if len(paragraphs) == 0 {
		return nil, fmt.Errorf("parsed document contains no paragraphs")
	}

	chunks := make([]*schema.Document, 0)
	var heading string
	var buffer string
	appendChunk := func(text string, page int) {
		text = strings.TrimSpace(text)
		if len([]rune(text)) < cfg.MinCharacters {
			return
		}
		chunkNumber := len(chunks)
		metadata := map[string]any{
			"document_id": input.DocumentID,
			"file_name":   input.FileName,
			"source":      input.Source,
			"chunk_id":    chunkNumber,
		}
		if page > 0 {
			metadata["page_number"] = page
		}
		if cfg.PreserveHeading && heading != "" {
			metadata["heading_path"] = heading
		}
		chunks = append(chunks, &schema.Document{
			ID:       fmt.Sprintf("%s:%d", input.DocumentID, chunkNumber),
			Content:  text,
			MetaData: metadata,
		})
	}
	for _, paragraph := range paragraphs {
		if isHeading(paragraph) {
			if buffer != "" {
				appendChunk(buffer, 1)
				buffer = ""
			}
			heading = strings.TrimSpace(paragraph)
			continue
		}
		candidate := paragraph
		if cfg.PreserveHeading && heading != "" {
			candidate = heading + "\n" + paragraph
		}
		if buffer == "" {
			buffer = candidate
			continue
		}
		joined := buffer + "\n\n" + candidate
		if len([]rune(joined)) > cfg.MaxCharacters {
			appendChunk(buffer, 1)
			overlap := tailRunes(buffer, cfg.OverlapChars)
			buffer = strings.TrimSpace(overlap + "\n\n" + candidate)
		} else {
			buffer = joined
		}
	}
	if buffer != "" {
		appendChunk(buffer, 1)
	}
	if len(chunks) == 0 {
		appendChunk(parsed.Text, 1)
	}
	return chunks, nil
}

// isHeading 识别 Markdown 的 # 标题行。
func isHeading(text string) bool {
	trimmed := strings.TrimSpace(text)
	if !strings.HasPrefix(trimmed, "#") {
		return false
	}
	return len(strings.TrimLeft(trimmed, "#")) < len(trimmed)
}

// tailRunes 取上一段末尾字符用于切片重叠，避免半个字符被截断。?
func tailRunes(text string, count int) string {
	if count <= 0 {
		return ""
	}
	runes := []rune(strings.TrimSpace(text))
	if len(runes) <= count {
		return string(runes)
	}
	start := len(runes) - count
	for start < len(runes) && unicode.IsSpace(runes[start]) {
		start++
	}
	return string(runes[start:])
}
