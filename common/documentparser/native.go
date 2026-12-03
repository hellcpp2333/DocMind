// native.go 提供 .txt、.md、.csv、.html、.docx、.pptx、.xlsx 的直接文本提取，
// 不依赖 MinerU 外部服务；输出与 MinerU 相同的 ParsedDocument 结构。
package documentparser

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/net/html"
)

// ParseByExtension 按文件扩展名分流：.pdf 由调用方走 MinerU，其余格式直接在内存中解析。
// content 是上传时已读取的原始字节；非 PDF 格式无需再次从 OSS 下载。
func ParseByExtension(filename string, content []byte, contentType string) (*ParsedDocument, error) {
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".txt", ".md", ".csv":
		return parsePlainText(content)
	case ".html":
		return parseHTMLContent(content)
	case ".docx":
		return parseDocx(content)
	case ".pptx":
		return parsePptx(content)
	case ".xlsx":
		return parseXlsx(content)
	default:
		return nil, fmt.Errorf("unsupported native document type: %s", ext)
	}
}

// IsPDF 判断文件扩展名是否为 .pdf；调用方据此决定是否走 MinerU 流程。
func IsPDF(filename string) bool {
	return strings.ToLower(filepath.Ext(filename)) == ".pdf"
}

// parsePlainText 直接读取 UTF-8 文本并构建单页 ParsedDocument。
func parsePlainText(content []byte) (*ParsedDocument, error) {
	text := strings.TrimSpace(string(content))
	if text == "" {
		return nil, errors.New("document text is empty")
	}
	return &ParsedDocument{
		ContentType: "text/plain",
		Text:        text,
		Pages:       []ParsedPage{{PageNumber: 1, Content: text}},
		Metadata:    map[string]string{},
	}, nil
}

// parseHTMLContent 剥离 script、style 和 HTML 标签，提取可见文本。
func parseHTMLContent(content []byte) (*ParsedDocument, error) {
	doc, err := html.Parse(bytes.NewReader(content))
	if err != nil {
		return nil, fmt.Errorf("parse HTML document: %w", err)
	}
	var text strings.Builder
	extractHTMLText(doc, &text)
	result := strings.TrimSpace(text.String())
	if result == "" {
		return nil, errors.New("HTML document contains no visible text")
	}
	return &ParsedDocument{
		ContentType: "text/html",
		Text:        result,
		Pages:       []ParsedPage{{PageNumber: 1, Content: result}},
		Metadata:    map[string]string{},
	}, nil
}

// extractHTMLText 递归遍历 HTML 节点树，跳过 script 和 style 元素。
func extractHTMLText(node *html.Node, builder *strings.Builder) {
	if node.Type == html.ElementNode {
		switch strings.ToLower(node.Data) {
		case "script", "style":
			return
		}
	}
	if node.Type == html.TextNode {
		trimmed := strings.TrimSpace(node.Data)
		if trimmed != "" {
			if builder.Len() > 0 {
				builder.WriteString("\n")
			}
			builder.WriteString(trimmed)
		}
	}
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		extractHTMLText(child, builder)
	}
}

// parseDocx 解析 word/document.xml 中的段落文本。
func parseDocx(content []byte) (*ParsedDocument, error) {
	reader, err := zip.NewReader(bytes.NewReader(content), int64(len(content)))
	if err != nil {
		return nil, fmt.Errorf("open docx archive: %w", err)
	}
	entry, err := findZipEntry(reader, "word/document.xml")
	if err != nil {
		return nil, err
	}
	data, err := readZipEntry(entry)
	if err != nil {
		return nil, err
	}
	texts, err := extractXMLTextNodes(data)
	if err != nil {
		return nil, fmt.Errorf("parse docx XML: %w", err)
	}
	result := strings.TrimSpace(strings.Join(texts, ""))
	if result == "" {
		return nil, errors.New("docx document contains no text")
	}
	return &ParsedDocument{
		ContentType: "text/plain",
		Text:        result,
		Pages:       []ParsedPage{{PageNumber: 1, Content: result}},
		Metadata:    map[string]string{},
	}, nil
}

// parsePptx 解析每页幻灯片的文本，按 slide 序号拆页。
func parsePptx(content []byte) (*ParsedDocument, error) {
	reader, err := zip.NewReader(bytes.NewReader(content), int64(len(content)))
	if err != nil {
		return nil, fmt.Errorf("open pptx archive: %w", err)
	}
	var pages []ParsedPage
	for _, entry := range reader.File {
		if entry.FileInfo().IsDir() {
			continue
		}
		name := path.Base(entry.Name)
		dir := path.Dir(entry.Name)
		if !strings.HasPrefix(dir, "ppt/slides") || !strings.HasPrefix(name, "slide") || !strings.HasSuffix(name, ".xml") || strings.Contains(name, "Layout") || strings.Contains(name, "Master") {
			continue
		}
		data, err := readZipEntry(entry)
		if err != nil {
			return nil, err
		}
		texts, err := extractXMLTextNodes(data)
		if err != nil {
			return nil, fmt.Errorf("parse slide XML %s: %w", name, err)
		}
		slideText := strings.Join(texts, " ")
		if strings.TrimSpace(slideText) == "" {
			continue
		}
		pageNum := extractSlideNumber(name)
		pages = append(pages, ParsedPage{PageNumber: pageNum, Content: strings.TrimSpace(slideText)})
	}
	if len(pages) == 0 {
		return nil, errors.New("pptx document contains no text")
	}
	sort.Slice(pages, func(i, j int) bool { return pages[i].PageNumber < pages[j].PageNumber })
	return buildMultiPageDoc("text/plain", pages), nil
}

// extractXMLTextNodes 遍历 XML 流并收集所有本地名为 t 的元素的文本内容。
// 适用于 docx 的 <w:t>、pptx 的 <a:t> 和 xlsx 共享字符串的 <t>，不依赖命名空间前缀。
func extractXMLTextNodes(data []byte) ([]string, error) {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	var texts []string
	inText := false
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		switch t := token.(type) {
		case xml.StartElement:
			if t.Name.Local == "t" {
				inText = true
			}
		case xml.CharData:
			if inText {
				texts = append(texts, string(t))
			}
		case xml.EndElement:
			if t.Name.Local == "t" {
				inText = false
			}
		}
	}
	return texts, nil
}

// extractSlideNumber 从 slide{N}.xml 文件名中提取序号。
func extractSlideNumber(name string) int {
	base := strings.TrimSuffix(path.Base(name), ".xml")
	base = strings.TrimPrefix(base, "slide")
	num, err := strconv.Atoi(base)
	if err != nil {
		return 0
	}
	return num
}

// parseXlsx 解析工作表单元格文本，按工作表拆页。
func parseXlsx(content []byte) (*ParsedDocument, error) {
	reader, err := zip.NewReader(bytes.NewReader(content), int64(len(content)))
	if err != nil {
		return nil, fmt.Errorf("open xlsx archive: %w", err)
	}
	sharedStrings, err := parseXlsxSharedStrings(reader)
	if err != nil {
		return nil, err
	}
	var pages []ParsedPage
	sheetIndex := 0
	for _, entry := range reader.File {
		if entry.FileInfo().IsDir() {
			continue
		}
		dir := path.Dir(entry.Name)
		if dir != "xl/worksheets" || !strings.HasSuffix(entry.Name, ".xml") {
			continue
		}
		data, err := readZipEntry(entry)
		if err != nil {
			return nil, err
		}
		var sheet xlsxSheet
		if err := xml.Unmarshal(data, &sheet); err != nil {
			return nil, fmt.Errorf("parse sheet XML %s: %w", entry.Name, err)
		}
		sheetText := sheet.Text(sharedStrings)
		if sheetText == "" {
			continue
		}
		sheetIndex++
		pages = append(pages, ParsedPage{PageNumber: sheetIndex, Content: sheetText})
	}
	if len(pages) == 0 {
		return nil, errors.New("xlsx document contains no text")
	}
	sort.Slice(pages, func(i, j int) bool { return pages[i].PageNumber < pages[j].PageNumber })
	return buildMultiPageDoc("text/plain", pages), nil
}

// xlsxSheet 表示 xl/worksheets/sheet{N}.xml 的最小解析结构。
type xlsxSheet struct {
	XMLName xml.Name  `xml:"worksheet"`
	Rows    []xlsxRow `xml:"sheetData>row"`
}

// xlsxRow 表示工作表中的一行。
type xlsxRow struct {
	Cells []xlsxCell `xml:"c"`
}

// xlsxCell 表示工作表中的单个单元格。
type xlsxCell struct {
	Type  string `xml:"t,attr"`
	Value struct {
		Content string `xml:",chardata"`
	} `xml:"v"`
}

// Text 将工作表的非空单元格按行以制表符连接。
func (s *xlsxSheet) Text(shared xlsxSharedStrings) string {
	var sb strings.Builder
	for _, row := range s.Rows {
		var line strings.Builder
		for _, cell := range row.Cells {
			cellText := cell.Text(shared)
			if cellText != "" {
				if line.Len() > 0 {
					line.WriteString("\t")
				}
				line.WriteString(cellText)
			}
		}
		if line.Len() > 0 {
			sb.WriteString(line.String())
			sb.WriteString("\n")
		}
	}
	return strings.TrimSpace(sb.String())
}

// Text 根据单元格类型返回文本内容；共享字符串类型从索引表取值。
func (c *xlsxCell) Text(shared xlsxSharedStrings) string {
	if c.Type == "s" {
		index, err := strconv.Atoi(strings.TrimSpace(c.Value.Content))
		if err != nil || index < 0 || index >= len(shared) {
			return ""
		}
		return shared[index]
	}
	return strings.TrimSpace(c.Value.Content)
}

// xlsxSharedStrings 表示共享字符串表。
type xlsxSharedStrings []string

// parseXlsxSharedStrings 提取 xl/sharedStrings.xml 中的共享字符串列表。
func parseXlsxSharedStrings(reader *zip.Reader) (xlsxSharedStrings, error) {
	entry, err := findZipEntry(reader, "xl/sharedStrings.xml")
	if err != nil {
		// 没有 sharedStrings 文件时返回空列表，不视为错误。
		return nil, nil
	}
	data, err := readZipEntry(entry)
	if err != nil {
		return nil, err
	}
	texts, err := extractXMLTextNodes(data)
	if err != nil {
		return nil, fmt.Errorf("parse sharedStrings XML: %w", err)
	}
	return texts, nil
}

// buildMultiPageDoc 将多页解析结果合并为统一的 ParsedDocument。
func buildMultiPageDoc(contentType string, pages []ParsedPage) *ParsedDocument {
	var sb strings.Builder
	for i, page := range pages {
		if i > 0 {
			sb.WriteString("\n\n")
		}
		sb.WriteString(page.Content)
	}
	return &ParsedDocument{
		ContentType: contentType,
		Text:        sb.String(),
		Pages:       pages,
		Metadata:    map[string]string{},
	}
}

// findZipEntry 按完整路径查找 ZIP 内部文件。
func findZipEntry(reader *zip.Reader, name string) (*zip.File, error) {
	for _, entry := range reader.File {
		if entry.Name == name {
			return entry, nil
		}
	}
	return nil, fmt.Errorf("entry %q not found in archive", name)
}

// readZipEntry 读取 ZIP 文件条目内容并限制大小。
func readZipEntry(entry *zip.File) ([]byte, error) {
	rc, err := entry.Open()
	if err != nil {
		return nil, fmt.Errorf("open archive entry %s: %w", entry.Name, err)
	}
	defer rc.Close()
	data, err := io.ReadAll(io.LimitReader(rc, 64<<20))
	if err != nil {
		return nil, fmt.Errorf("read archive entry %s: %w", entry.Name, err)
	}
	return data, nil
}
