package model

import (
	"time"

	"gorm.io/gorm"
)

// RAGDocument 记录用户文档的归属、来源、内容哈希和索引状态。
type RAGDocument struct {
	ID          string         `gorm:"primaryKey;type:varchar(64)" json:"document_id"`
	UserName    string         `gorm:"index;not null;type:varchar(50)" json:"username"`
	FileName    string         `gorm:"type:varchar(255);not null" json:"file_name"`
	Source      string         `gorm:"type:varchar(2048)" json:"source"`
	ContentHash string         `gorm:"index;type:char(64);not null" json:"content_hash"`
	Status      string         `gorm:"type:varchar(20);not null" json:"status"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}
