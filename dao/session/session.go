// Package session 提供会话表的增删查，供服务层编排使用。
package session

import (
	"fmt"

	"DocMind/common/mysql"
	"DocMind/model"

	"gorm.io/gorm"
)

// GetSessionsByUserName 按创建时间倒序返回用户全部会话。
func GetSessionsByUserName(userName string) ([]model.Session, error) {
	if mysql.DB == nil {
		return nil, fmt.Errorf("mysql is not initialized")
	}
	var sessions []model.Session
	err := mysql.DB.Where("user_name = ?", userName).Order("created_at desc").Find(&sessions).Error
	return sessions, err
}

// GetAllSessions 返回全部会话，供启动恢复流程读取持久化的 modelType。
func GetAllSessions() ([]model.Session, error) {
	if mysql.DB == nil {
		return nil, fmt.Errorf("mysql is not initialized")
	}
	var sessions []model.Session
	err := mysql.DB.Find(&sessions).Error
	return sessions, err
}

// CreateSession 创建会话记录。
func CreateSession(session *model.Session) (*model.Session, error) {
	err := mysql.DB.Create(session).Error
	return session, err
}

// GetSessionByID 按主键查询会话。
func GetSessionByID(sessionID string) (*model.Session, error) {
	var session model.Session
	err := mysql.DB.Where("id = ?", sessionID).First(&session).Error
	return &session, err
}

// GetSessionByUserAndID 按用户名和会话 ID 查询，用于历史接口的归属校验。
func GetSessionByUserAndID(userName, sessionID string) (*model.Session, error) {
	var session model.Session
	err := mysql.DB.Where("user_name = ? AND id = ?", userName, sessionID).First(&session).Error
	return &session, err
}

// IsNotFound 判断是否为记录不存在错误，与 ragdocument 同风格。
func IsNotFound(err error) bool {
	return err == gorm.ErrRecordNotFound
}
