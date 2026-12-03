package model

// RAGDocumentInfo 是上传接口返回的逐文档结果。
type RAGDocumentInfo struct {
	DocumentID  string `json:"document_id"`
	FileName    string `json:"file_name"`
	DocumentURL string `json:"document_url"`
	Status      string `json:"status"`
	Error       string `json:"error,omitempty"`
}
