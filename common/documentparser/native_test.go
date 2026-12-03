package documentparser

import (
	"archive/zip"
	"bytes"
	"strings"
	"testing"
)

func TestParsePlainText(t *testing.T) {
	tests := []struct {
		name     string
		filename string
		content  string
		wantText string
		wantErr  bool
	}{
		{name: "txt", filename: "notes.txt", content: "hello world", wantText: "hello world"},
		{name: "md", filename: "doc.md", content: "# Title\n\nBody text", wantText: "# Title\n\nBody text"},
		{name: "csv", filename: "data.csv", content: "a,b\n1,2", wantText: "a,b\n1,2"},
		{name: "empty", filename: "empty.txt", content: "", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			doc, err := ParseByExtension(tc.filename, []byte(tc.content), "")
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if doc.Text != tc.wantText {
				t.Fatalf("text mismatch: got %q want %q", doc.Text, tc.wantText)
			}
			if len(doc.Pages) != 1 || doc.Pages[0].Content != tc.wantText {
				t.Fatalf("pages mismatch: %+v", doc.Pages)
			}
		})
	}
}

func TestParseHTMLContent(t *testing.T) {
	html := "<html><head><style>p{color:red}</style><script>alert(1)</script></head><body><p>Hello</p><h1>World</h1></body></html>"
	doc, err := ParseByExtension("page.html", []byte(html), "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Contains(doc.Text, "alert") || strings.Contains(doc.Text, "color") {
		t.Fatalf("script/style leaked into text: %q", doc.Text)
	}
	if !strings.Contains(doc.Text, "Hello") || !strings.Contains(doc.Text, "World") {
		t.Fatalf("visible text missing: %q", doc.Text)
	}
}

func TestParseHTMLContentEmpty(t *testing.T) {
	html := "<html><head><script>var x=1;</script><style>a{}</style></head><body></body></html>"
	_, err := ParseByExtension("page.html", []byte(html), "")
	if err == nil {
		t.Fatal("expected error for HTML with no visible text")
	}
}

func TestParseUnsupportedExtension(t *testing.T) {
	_, err := ParseByExtension("file.doc", []byte("test"), "")
	if err == nil || !strings.Contains(err.Error(), "unsupported native document type") {
		t.Fatalf("expected unsupported type error, got: %v", err)
	}
}

func TestIsPDF(t *testing.T) {
	tests := []struct {
		filename string
		want     bool
	}{
		{"test.pdf", true},
		{"TEST.PDF", true},
		{"test.txt", false},
		{"test.docx", false},
		{"noext", false},
	}
	for _, tc := range tests {
		if got := IsPDF(tc.filename); got != tc.want {
			t.Errorf("IsPDF(%q) = %v, want %v", tc.filename, got, tc.want)
		}
	}
}

// buildTestDocx 构造最小可用的 docx ZIP。
func buildTestDocx(t *testing.T, docXML string) []byte {
	t.Helper()
	var buf bytes.Buffer
	writer := zip.NewWriter(&buf)
	entry, err := writer.Create("word/document.xml")
	if err != nil {
		t.Fatalf("create docx entry: %v", err)
	}
	entry.Write([]byte(docXML))
	writer.Close()
	return buf.Bytes()
}

func TestParseDocx(t *testing.T) {
	docXML := `<?xml version="1.0" encoding="UTF-8"?>
<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">
<w:body>
<w:p><w:r><w:t>Hello</w:t></w:r><w:r><w:t> World</w:t></w:r></w:p>
<w:p><w:r><w:t>Second paragraph</w:t></w:r></w:p>
</w:body>
</w:document>`
	data := buildTestDocx(t, docXML)
	doc, err := ParseByExtension("test.docx", data, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(doc.Text, "Hello World") {
		t.Fatalf("missing first paragraph: %q", doc.Text)
	}
	if !strings.Contains(doc.Text, "Second paragraph") {
		t.Fatalf("missing second paragraph: %q", doc.Text)
	}
}

func TestParseDocxEmpty(t *testing.T) {
	docXML := `<?xml version="1.0" encoding="UTF-8"?>
<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">
<w:body></w:body>
</w:document>`
	data := buildTestDocx(t, docXML)
	_, err := ParseByExtension("test.docx", data, "")
	if err == nil {
		t.Fatal("expected error for empty docx")
	}
}

func TestParseDocxCorrupt(t *testing.T) {
	_, err := ParseByExtension("test.docx", []byte("not a zip"), "")
	if err == nil || !strings.Contains(err.Error(), "open docx archive") {
		t.Fatalf("expected corrupt archive error, got: %v", err)
	}
}

// buildTestPptx 构造最小可用的 pptx ZIP。
func buildTestPptx(t *testing.T, slides map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	writer := zip.NewWriter(&buf)
	for name, content := range slides {
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatalf("create pptx entry %s: %v", name, err)
		}
		entry.Write([]byte(content))
	}
	writer.Close()
	return buf.Bytes()
}

func TestParsePptx(t *testing.T) {
	slide1 := `<?xml version="1.0" encoding="UTF-8"?>
<p:sld xmlns:p="http://schemas.openxmlformats.org/presentationml/2006/main" xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main">
<p:cSld><p:spTree><a:t>First slide</a:t><a:t> text</a:t></p:spTree></p:cSld>
</p:sld>`
	slide2 := `<?xml version="1.0" encoding="UTF-8"?>
<p:sld xmlns:p="http://schemas.openxmlformats.org/presentationml/2006/main" xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main">
<p:cSld><p:spTree><a:t>Second slide</a:t></p:spTree></p:cSld>
</p:sld>`
	data := buildTestPptx(t, map[string]string{
		"ppt/slides/slide1.xml": slide1,
		"ppt/slides/slide2.xml": slide2,
	})
	doc, err := ParseByExtension("test.pptx", data, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(doc.Pages) != 2 {
		t.Fatalf("expected 2 pages, got %d", len(doc.Pages))
	}
	if doc.Pages[0].PageNumber != 1 || !strings.Contains(doc.Pages[0].Content, "First slide") {
		t.Fatalf("page 1 mismatch: %+v", doc.Pages[0])
	}
	if doc.Pages[1].PageNumber != 2 || !strings.Contains(doc.Pages[1].Content, "Second slide") {
		t.Fatalf("page 2 mismatch: %+v", doc.Pages[1])
	}
}

func TestParseXlsx(t *testing.T) {
	var buf bytes.Buffer
	writer := zip.NewWriter(&buf)

	sharedXML := `<?xml version="1.0" encoding="UTF-8"?>
<sst xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" count="2" uniqueCount="2">
<si><t>Name</t></si>
<si><t>Value</t></si>
</sst>`
	entry, _ := writer.Create("xl/sharedStrings.xml")
	entry.Write([]byte(sharedXML))

	sheetXML := `<?xml version="1.0" encoding="UTF-8"?>
<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">
<sheetData>
<row r="1"><c r="A1" t="s"><v>0</v></c><c r="B1" t="s"><v>1</v></c></row>
<row r="2"><c r="A2"><v>42</v></c></row>
</sheetData>
</worksheet>`
	entry2, _ := writer.Create("xl/worksheets/sheet1.xml")
	entry2.Write([]byte(sheetXML))
	writer.Close()

	doc, err := ParseByExtension("test.xlsx", buf.Bytes(), "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(doc.Text, "Name\tValue") {
		t.Fatalf("missing shared string row: %q", doc.Text)
	}
	if !strings.Contains(doc.Text, "42") {
		t.Fatalf("missing numeric cell: %q", doc.Text)
	}
}

func TestParseXlsxNoSharedStrings(t *testing.T) {
	var buf bytes.Buffer
	writer := zip.NewWriter(&buf)
	sheetXML := `<?xml version="1.0" encoding="UTF-8"?>
<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">
<sheetData>
<row r="1"><c r="A1"><v>100</v></c></row>
</sheetData>
</worksheet>`
	entry, _ := writer.Create("xl/worksheets/sheet1.xml")
	entry.Write([]byte(sheetXML))
	writer.Close()

	doc, err := ParseByExtension("test.xlsx", buf.Bytes(), "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(doc.Text, "100") {
		t.Fatalf("missing numeric value: %q", doc.Text)
	}
}

func TestParseXlsxEmpty(t *testing.T) {
	var buf bytes.Buffer
	writer := zip.NewWriter(&buf)
	sheetXML := `<?xml version="1.0" encoding="UTF-8"?>
<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">
<sheetData></sheetData>
</worksheet>`
	entry, _ := writer.Create("xl/worksheets/sheet1.xml")
	entry.Write([]byte(sheetXML))
	writer.Close()

	_, err := ParseByExtension("test.xlsx", buf.Bytes(), "")
	if err == nil {
		t.Fatal("expected error for empty xlsx")
	}
}
