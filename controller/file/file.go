// Package file 将文件上传 HTTP 请求交给知识库上传服务，不在控制器中操作索引。
package file

import (
	"log"
	"net/http"
	"strconv"
	"strings"

	"DocMind/common/code"
	"DocMind/controller"
	"DocMind/model"
	"DocMind/service/file"

	"github.com/gin-gonic/gin"
)

// UploadFileResponse 返回逐文档摄取结果。
type UploadFileResponse struct {
	Documents []model.RAGDocumentInfo `json:"documents,omitempty"`
	controller.Response
}

// DocumentStatusResponse 返回单个文档的摄取状态。
type DocumentStatusResponse struct {
	Document model.RAGDocumentInfo `json:"document"`
	controller.Response
}

// DocumentListResponse 返回当前用户的文档列表。
type DocumentListResponse struct {
	Documents []model.RAGDocumentInfo `json:"documents,omitempty"`
	controller.Response
}

// UploadRagFile 读取重复 file 字段并交给服务层异步摄取，立即返回 processing 状态。
func UploadRagFile(c *gin.Context) {
	res := new(UploadFileResponse)
	username := c.GetString("userName")
	if username == "" {
		log.Println("Username not found in context")
		c.JSON(http.StatusOK, res.CodeOf(code.CodeInvalidToken))
		return
	}
	form, err := c.MultipartForm()
	if err != nil {
		log.Println("MultipartForm fail ", err)
		c.JSON(http.StatusOK, res.CodeOf(code.CodeInvalidParams))
		return
	}
	files := form.File["file"]
	if len(files) == 0 {
		c.JSON(http.StatusOK, res.CodeOf(code.CodeInvalidParams))
		return
	}
	results, err := file.AcceptRagFiles(username, files)
	res.Documents = results
	if err != nil {
		log.Println("UploadFile fail ", err)
		c.JSON(http.StatusOK, res.CodeOf(code.CodeServerBusy))
		return
	}
	res.Success()
	c.JSON(http.StatusOK, res)
}

// QueryRagDocument 从查询参数读取 document_id，返回当前用户名下文档的摄取状态。
func QueryRagDocument(c *gin.Context) {
	res := new(DocumentStatusResponse)
	username := c.GetString("userName")
	if username == "" {
		log.Println("Username not found in context")
		c.JSON(http.StatusOK, res.CodeOf(code.CodeInvalidToken))
		return
	}
	documentID := strings.TrimSpace(c.Query("document_id"))
	if documentID == "" {
		c.JSON(http.StatusOK, res.CodeOf(code.CodeInvalidParams))
		return
	}
	status, err := file.QueryRagDocumentStatus(username, documentID)
	if err != nil {
		log.Println("QueryRagDocument fail ", err)
		c.JSON(http.StatusOK, res.CodeOf(code.CodeRecordNotFound))
		return
	}
	res.Document = *status
	res.Success()
	c.JSON(http.StatusOK, res)
}

// ListRagDocuments 返回当前用户的文档列表，limit 走查询参数（默认 100，上限 200）。
func ListRagDocuments(c *gin.Context) {
	res := new(DocumentListResponse)
	username := c.GetString("userName")
	if username == "" {
		log.Println("Username not found in context")
		c.JSON(http.StatusOK, res.CodeOf(code.CodeInvalidToken))
		return
	}
	limit := 100
	if raw := c.Query("limit"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			limit = parsed
		}
	}
	documents, err := file.ListRagDocuments(username, limit)
	if err != nil {
		log.Println("ListRagDocuments fail ", err)
		c.JSON(http.StatusOK, res.CodeOf(code.CodeServerBusy))
		return
	}
	res.Documents = documents
	res.Success()
	c.JSON(http.StatusOK, res)
}
