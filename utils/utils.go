package utils

import (
	"DocMind/model"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"github.com/cloudwego/eino/schema"
	"math/rand"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// GetRandomNumbers 生成指定长度的数字验证码。
func GetRandomNumbers(num int) string {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	code := ""
	for i := 0; i < num; i++ {
		// 0~9随机数
		digit := r.Intn(10)
		code += strconv.Itoa(digit)
	}
	return code
}

// MD5 生成字符串摘要，不用于密码存储。
func MD5(str string) string {
	m := md5.New()
	m.Write([]byte(str))
	return hex.EncodeToString(m.Sum(nil))
}

// ConvertToModelMessage 将模型消息转换为数据库消息。
func ConvertToModelMessage(sessionID string, userName string, msg *schema.Message) *model.Message {
	return &model.Message{
		SessionID: sessionID,
		UserName:  userName,
		Content:   msg.Content,
	}
}

// ConvertToSchemaMessages 将数据库消息转换为模型输入。
func ConvertToSchemaMessages(megs []*model.Message) []*schema.Message {
	schemaMegs := make([]*schema.Message, 0, len(megs))
	for _, m := range megs {
		role := schema.Assistant
		if m.IsUser {
			role = schema.User
		}
		schemaMegs = append(schemaMegs, &schema.Message{
			Role:    role,
			Content: m.Content,
		})
	}
	return schemaMegs
}

// RemoveAllFilesInDir 删除目录下的直接文件，不递归子目录。
func RemoveAllFilesInDir(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil // 目录不存在就算了
		}
		return err
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			filePath := filepath.Join(dir, entry.Name())
			if err := os.Remove(filePath); err != nil {
				return err
			}
		}
	}
	return nil
}

// ValidateFile 校验上传文件名、大小和扩展名。
func ValidateFile(file *multipart.FileHeader) error {
	if file == nil {
		return fmt.Errorf("document file is required")
	}
	if strings.TrimSpace(file.Filename) == "" || strings.ContainsAny(file.Filename, "\\/\x00") {
		return fmt.Errorf("document filename is invalid")
	}
	if file.Size <= 0 {
		return fmt.Errorf("uploaded document is empty")
	}
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if _, ok := supportedDocumentTypes[ext]; !ok {
		return fmt.Errorf("unsupported document type: %s", ext)
	}
	return nil
}

// ValidateFileContent 校验文件头和文本编码，返回对象存储 MIME 类型。
func ValidateFileContent(file *multipart.FileHeader, content []byte) (string, error) {
	if err := ValidateFile(file); err != nil {
		return "", err
	}
	if len(content) == 0 {
		return "", fmt.Errorf("uploaded document is empty")
	}
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext == ".pdf" && !strings.HasPrefix(string(content), "%PDF-") {
		return "", fmt.Errorf("document header does not match PDF format")
	}
	if ext == ".docx" || ext == ".pptx" || ext == ".xlsx" {
		if len(content) < 4 || string(content[:2]) != "PK" {
			return "", fmt.Errorf("document header does not match Office Open XML format")
		}
	}
	if ext == ".html" {
		probe := strings.TrimSpace(string(content))
		if !strings.Contains(probe, "<") || !strings.Contains(probe, ">") {
			return "", fmt.Errorf("document content does not match HTML format")
		}
	}
	if ext == ".txt" || ext == ".md" || ext == ".csv" {
		if !utf8.Valid(content) || strings.IndexByte(string(content), 0) >= 0 {
			return "", fmt.Errorf("document is not valid UTF-8 text")
		}
	}
	contentType := http.DetectContentType(content)
	if strings.HasPrefix(contentType, "application/x-dosexec") {
		return "", fmt.Errorf("executable documents are not allowed")
	}
	return contentTypeForExtension(ext), nil
}

var supportedDocumentTypes = map[string]struct{}{
	".txt": {}, ".md": {}, ".html": {}, ".pdf": {},
	".docx": {}, ".pptx": {}, ".xlsx": {}, ".csv": {},
}

// contentTypeForExtension 返回受支持扩展名的标准 MIME 类型。
func contentTypeForExtension(ext string) string {
	switch ext {
	case ".txt":
		return "text/plain; charset=utf-8"
	case ".md":
		return "text/markdown; charset=utf-8"
	case ".html":
		return "text/html; charset=utf-8"
	case ".pdf":
		return "application/pdf"
	case ".docx":
		return "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	case ".pptx":
		return "application/vnd.openxmlformats-officedocument.presentationml.presentation"
	case ".xlsx":
		return "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	case ".csv":
		return "text/csv; charset=utf-8"
	default:
		return "application/octet-stream"
	}
}
