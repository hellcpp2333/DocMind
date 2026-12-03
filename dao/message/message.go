package message

import (
	"context"
	"fmt"

	"DocMind/common/mysql"
	"DocMind/model"
)

func CreateMessageContext(ctx context.Context, message *model.Message) (*model.Message, error) {
	if mysql.DB == nil {
		return nil, fmt.Errorf("mysql is not initialized")
	}
	if message == nil {
		return nil, fmt.Errorf("message is nil")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	return message, mysql.DB.WithContext(ctx).Create(message).Error
}

func GetAllMessages() ([]model.Message, error) {
	if mysql.DB == nil {
		return nil, fmt.Errorf("mysql is not initialized")
	}
	var msgs []model.Message
	err := mysql.DB.Order("created_at asc").Find(&msgs).Error
	return msgs, err
}

// GetMessagesBySessionID 按时间正序返回指定用户会话的消息，用于历史接口的数据库回退。
func GetMessagesBySessionID(userName, sessionID string) ([]model.Message, error) {
	if mysql.DB == nil {
		return nil, fmt.Errorf("mysql is not initialized")
	}
	var msgs []model.Message
	err := mysql.DB.Where("user_name = ? AND session_id = ?", userName, sessionID).Order("created_at asc").Find(&msgs).Error
	return msgs, err
}
