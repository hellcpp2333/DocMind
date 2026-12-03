package ragdocument

import (
	"fmt"

	"DocMind/common/mysql"
	"DocMind/model"

	"gorm.io/gorm"
)

// Create 创建文档摄取记录。
func Create(document *model.RAGDocument) error {
	if mysql.DB == nil {
		return fmt.Errorf("mysql is not initialized")
	}
	if document == nil {
		return fmt.Errorf("document is nil")
	}
	return mysql.DB.Create(document).Error
}

// FindByUserAndHash 查询同一用户下相同内容哈希的文档。
func FindByUserAndHash(username, contentHash string) (*model.RAGDocument, error) {
	if mysql.DB == nil {
		return nil, fmt.Errorf("mysql is not initialized")
	}
	var document model.RAGDocument
	err := mysql.DB.Where("user_name = ? AND content_hash = ?", username, contentHash).First(&document).Error
	if err != nil {
		return nil, err
	}
	return &document, nil
}

// CountByIDs 统计属于当前用户的指定文档数量。
func CountByIDs(username string, documentIDs []string) (int64, error) {
	if mysql.DB == nil {
		return 0, fmt.Errorf("mysql is not initialized")
	}
	if len(documentIDs) == 0 {
		return 0, fmt.Errorf("document IDs are empty")
	}
	var count int64
	if err := mysql.DB.Model(new(model.RAGDocument)).Where("user_name = ? AND id IN ?", username, documentIDs).Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

// MarkFailed 将文档状态更新为失败。
func MarkFailed(documentID string) error {
	if mysql.DB == nil {
		return fmt.Errorf("mysql is not initialized")
	}
	return mysql.DB.Model(new(model.RAGDocument)).Where("id = ?", documentID).Update("status", "failed").Error
}

// MarkIndexed 在 Milvus 写入成功后更新状态为已索引。
func MarkIndexed(documentID string) error {
	if mysql.DB == nil {
		return fmt.Errorf("mysql is not initialized")
	}
	return mysql.DB.Model(new(model.RAGDocument)).Where("id = ?", documentID).Update("status", "indexed").Error
}

// IsNotFound 判断是否为记录不存在错误。
func IsNotFound(err error) bool {
	return err == gorm.ErrRecordNotFound
}

// FindByUserAndID 按用户名和文档 ID 查询单条记录，用于后台摄取和状态查询。
func FindByUserAndID(username, documentID string) (*model.RAGDocument, error) {
	if mysql.DB == nil {
		return nil, fmt.Errorf("mysql is not initialized")
	}
	var document model.RAGDocument
	err := mysql.DB.Where("user_name = ? AND id = ?", username, documentID).First(&document).Error
	if err != nil {
		return nil, err
	}
	return &document, nil
}

// GetDocumentsByUser 按创建时间倒序返回用户文档，limit 限制返回条数。
func GetDocumentsByUser(userName string, limit int) ([]model.RAGDocument, error) {
	if mysql.DB == nil {
		return nil, fmt.Errorf("mysql is not initialized")
	}
	var documents []model.RAGDocument
	query := mysql.DB.Where("user_name = ?", userName).Order("created_at desc")
	if limit > 0 {
		query = query.Limit(limit)
	}
	err := query.Find(&documents).Error
	return documents, err
}
