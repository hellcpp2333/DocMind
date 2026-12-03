// Package session 编排会话创建、内存历史和模型生成，HTTP 绑定与响应封装由控制器负责。
package session

import (
	"DocMind/common/aihelper"
	"DocMind/common/code"
	messageDAO "DocMind/dao/message"
	sessionDAO "DocMind/dao/session"
	"DocMind/model"
	"context"
	"log"
	"net/http"
	"strings"

	"github.com/google/uuid"
)

// 当前会话调用统一使用后台上下文，客户端断开不会自动取消远程模型请求。
var ctx = context.Background()

// GetUserSessionsByUserName 返回数据库中的用户会话列表，标题取自建会话时的首个问题。
func GetUserSessionsByUserName(userName string) ([]model.SessionInfo, error) {
	sessions, err := sessionDAO.GetSessionsByUserName(userName)
	if err != nil {
		return nil, err
	}

	SessionInfos := make([]model.SessionInfo, 0, len(sessions))
	for i := range sessions {
		SessionInfos = append(SessionInfos, model.SessionInfo{
			SessionID: sessions[i].ID,
			Title:     sessions[i].Title,
		})
	}

	return SessionInfos, nil
}

// CreateSessionAndSendMessage 创建会话并同步生成首条回答。
func CreateSessionAndSendMessage(userName string, userQuestion string, modelType string, documentIDs ...[]string) (string, string, code.Code) {
	//1：创建一个新的会话
	newSession := &model.Session{
		ID:        uuid.New().String(),
		UserName:  userName,
		Title:     userQuestion, // 会话标题取首条问题，未在此处截断数据库字段长度。
		ModelType: modelType,
	}
	createdSession, err := sessionDAO.CreateSession(newSession)
	if err != nil {
		log.Println("CreateSessionAndSendMessage CreateSession error:", err)
		return "", "", code.CodeServerBusy
	}

	//2：获取AIHelper并通过其管理消息
	manager := aihelper.GetGlobalManager()
	config := map[string]interface{}{"username": userName}
	if len(documentIDs) > 0 {
		config["documentIDs"] = append([]string(nil), documentIDs[0]...)
	}
	helper, err := manager.GetOrCreateAIHelper(userName, createdSession.ID, modelType, config)
	if err != nil {
		log.Println("CreateSessionAndSendMessage GetOrCreateAIHelper error:", err)
		return "", "", code.AIModelFail
	}
	helper.SetDocumentIDs(documentIDsValue(documentIDs))

	//3：生成AI回复
	aiResponse, err_ := helper.GenerateResponse(userName, ctx, userQuestion)
	if err_ != nil {
		log.Println("CreateSessionAndSendMessage GenerateResponse error:", err_)
		return "", "", code.AIModelFail
	}

	return createdSession.ID, aiResponse.Content, code.CodeSuccess
}

// CreateStreamSessionOnly 仅创建会话记录，不调用模型。
func CreateStreamSessionOnly(userName string, userQuestion string, modelType string) (string, code.Code) {
	newSession := &model.Session{
		ID:        uuid.New().String(),
		UserName:  userName,
		Title:     userQuestion,
		ModelType: modelType,
	}
	createdSession, err := sessionDAO.CreateSession(newSession)
	if err != nil {
		log.Println("CreateStreamSessionOnly CreateSession error:", err)
		return "", code.CodeServerBusy
	}
	return createdSession.ID, code.CodeSuccess
}

// StreamMessageToExistingSession 获取或创建助手并流式推送回答。
func StreamMessageToExistingSession(userName string, sessionID string, userQuestion string, modelType string, writer http.ResponseWriter, documentIDs ...[]string) code.Code {
	// 确保 writer 支持 Flush
	flusher, ok := writer.(http.Flusher)
	if !ok {
		log.Println("StreamMessageToExistingSession: streaming unsupported")
		return code.CodeServerBusy
	}

	manager := aihelper.GetGlobalManager()
	config := map[string]interface{}{"username": userName}
	if len(documentIDs) > 0 {
		config["documentIDs"] = append([]string(nil), documentIDs[0]...)
	}
	helper, err := manager.GetOrCreateAIHelper(userName, sessionID, modelType, config)
	if err != nil {
		log.Println("StreamMessageToExistingSession GetOrCreateAIHelper error:", err)
		return code.AIModelFail
	}
	helper.SetDocumentIDs(documentIDsValue(documentIDs))

	cb := func(msg string) {
		// 此日志包含生成原文，部署时需考虑对话内容的敏感性。
		// SSE 事件以空行结束；内容换行转义为多行 data: 行，避免 Markdown 空行破坏帧边界。
		_, err := writer.Write([]byte("data: " + strings.ReplaceAll(msg, "\n", "\ndata: ") + "\n\n"))
		if err != nil {
			log.Println("[SSE] Write error:", err)
			return
		}
		flusher.Flush() // 每个片段及时刷新，避免等待响应缓冲区积满。
	}

	_, err_ := helper.StreamResponse(userName, ctx, cb, userQuestion)
	if err_ != nil {
		log.Println("StreamMessageToExistingSession StreamResponse error:", err_)
		return code.AIModelFail
	}

	_, err = writer.Write([]byte("data: [DONE]\n\n"))
	if err != nil {
		log.Println("StreamMessageToExistingSession write DONE error:", err)
		return code.AIModelFail
	}
	flusher.Flush()

	return code.CodeSuccess
}

// CreateStreamSessionAndSendMessage 创建会话后执行流式生成。
func CreateStreamSessionAndSendMessage(userName string, userQuestion string, modelType string, writer http.ResponseWriter, documentIDs ...[]string) (string, code.Code) {

	sessionID, code_ := CreateStreamSessionOnly(userName, userQuestion, modelType)
	if code_ != code.CodeSuccess {
		return "", code_
	}

	code_ = StreamMessageToExistingSession(userName, sessionID, userQuestion, modelType, writer, documentIDs...)
	if code_ != code.CodeSuccess {

		return sessionID, code_
	}

	return sessionID, code.CodeSuccess
}

// ChatSend 在已有会话中同步生成回答。
func ChatSend(userName string, sessionID string, userQuestion string, modelType string, documentIDs ...[]string) (string, code.Code) {
	//1：获取AIHelper
	manager := aihelper.GetGlobalManager()
	config := map[string]interface{}{"username": userName}
	if len(documentIDs) > 0 {
		config["documentIDs"] = append([]string(nil), documentIDs[0]...)
	}
	helper, err := manager.GetOrCreateAIHelper(userName, sessionID, modelType, config)
	if err != nil {
		log.Println("ChatSend GetOrCreateAIHelper error:", err)
		return "", code.AIModelFail
	}
	helper.SetDocumentIDs(documentIDsValue(documentIDs))

	//2：生成AI回复
	aiResponse, err_ := helper.GenerateResponse(userName, ctx, userQuestion)
	if err_ != nil {
		log.Println("ChatSend GenerateResponse error:", err_)
		return "", code.AIModelFail
	}

	return aiResponse.Content, code.CodeSuccess
}

// documentIDsValue 提取可变参数中的文档范围副本。
func documentIDsValue(documentIDs [][]string) []string {
	if len(documentIDs) == 0 {
		return nil
	}
	return append([]string(nil), documentIDs[0]...)
}

// GetChatHistory 优先返回内存助手的历史；服务重启等场景回退数据库，跨用户按不存在处理。
func GetChatHistory(userName string, sessionID string) ([]model.History, code.Code) {
	// 获取AIHelper中的消息历史
	manager := aihelper.GetGlobalManager()
	helper, exists := manager.GetAIHelper(userName, sessionID)
	if exists {
		return toHistory(helper.GetMessages()), code.CodeSuccess
	}

	// 内存未命中（如服务重启后该会话未被访问），回退数据库；先校验会话归属。
	if _, err := sessionDAO.GetSessionByUserAndID(userName, sessionID); err != nil {
		if sessionDAO.IsNotFound(err) {
			return nil, code.CodeRecordNotFound
		}
		log.Println("GetChatHistory query session error:", err)
		return nil, code.CodeServerBusy
	}
	msgs, err := messageDAO.GetMessagesBySessionID(userName, sessionID)
	if err != nil {
		log.Println("GetChatHistory query messages error:", err)
		return nil, code.CodeServerBusy
	}

	dbMessages := make([]*model.Message, 0, len(msgs))
	for i := range msgs {
		dbMessages = append(dbMessages, &msgs[i])
	}
	return toHistory(dbMessages), code.CodeSuccess
}

// toHistory 将消息列表转换为响应历史；角色直接读取 IsUser 字段，不再按位置推断。
func toHistory(messages []*model.Message) []model.History {
	history := make([]model.History, 0, len(messages))
	for _, msg := range messages {
		if msg == nil {
			continue
		}
		history = append(history, model.History{
			IsUser:  msg.IsUser,
			Content: msg.Content,
		})
	}
	return history
}

// ChatStreamSend 复用已有会话的流式生成入口。
func ChatStreamSend(userName string, sessionID string, userQuestion string, modelType string, writer http.ResponseWriter, documentIDs ...[]string) code.Code {

	return StreamMessageToExistingSession(userName, sessionID, userQuestion, modelType, writer, documentIDs...)
}
