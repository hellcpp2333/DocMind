package model

import (
	"time"

	"gorm.io/gorm"
)

type Session struct {
	ID       string `gorm:"primaryKey;type:varchar(36)" json:"id"`
	UserName string `gorm:"index;not null" json:"username"`
	Title    string `gorm:"type:varchar(100)" json:"title"`
	// ModelType 持久化会话使用的模型类型，供重启恢复助手时读取；AutoMigrate 负责加列。
	ModelType string         `gorm:"type:varchar(8);default '1'" json:"model_type"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type SessionInfo struct {
	SessionID string `json:"sessionId"`
	Title     string `json:"name"`
}
