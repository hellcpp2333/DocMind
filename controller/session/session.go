// Package session 处理会话接口的 JSON 绑定及 SSE 响应，用户身份由 JWT 中间件写入上下文。
package session

import (
	"DocMind/common/code"
	"DocMind/controller"
	"DocMind/model"
	"DocMind/service/session"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

// 请求和响应结构保持既有 JSON 字段名，document_ids 为可选过滤条件。
type (
	GetUserSessionsResponse struct {
		controller.Response
		Sessions []model.SessionInfo `json:"sessions,omitempty"`
	}
	CreateSessionAndSendMessageRequest struct {
		UserQuestion string   `json:"question" binding:"required"`
		ModelType    string   `json:"modelType" binding:"required"`
		DocumentIDs  []string `json:"document_ids,omitempty"`
	}
	CreateSessionAndSendMessageResponse struct {
		AiInformation string `json:"Information,omitempty"`
		SessionID     string `json:"sessionId,omitempty"`
		controller.Response
	}
	ChatSendRequest struct {
		UserQuestion string   `json:"question" binding:"required"`
		ModelType    string   `json:"modelType" binding:"required"`
		SessionID    string   `json:"sessionId,omitempty" binding:"required"`
		DocumentIDs  []string `json:"document_ids,omitempty"`
	}
	ChatSendResponse struct {
		AiInformation string `json:"Information,omitempty"`
		controller.Response
	}
	ChatHistoryRequest struct {
		SessionID string `form:"sessionId" binding:"required"`
	}
	ChatHistoryResponse struct {
		History []model.History `json:"history"`
		controller.Response
	}
)

// GetUserSessionsByUserName 从 JWT 上下文读取用户并返回会话。
func GetUserSessionsByUserName(c *gin.Context) {
	res := new(GetUserSessionsResponse)
	userName := c.GetString("userName") // 由 JWT 中间件写入，不从请求体读取身份。

	userSessions, err := session.GetUserSessionsByUserName(userName)
	if err != nil {
		c.JSON(http.StatusOK, res.CodeOf(code.CodeServerBusy))
		return
	}

	res.Success()
	res.Sessions = userSessions
	c.JSON(http.StatusOK, res)
}

// CreateSessionAndSendMessage 绑定请求、创建会话并返回首条回答。
func CreateSessionAndSendMessage(c *gin.Context) {
	req := new(CreateSessionAndSendMessageRequest)
	res := new(CreateSessionAndSendMessageResponse)
	userName := c.GetString("userName") // 由 JWT 中间件写入，不从请求体读取身份。
	if err := c.ShouldBindJSON(req); err != nil {
		c.JSON(http.StatusOK, res.CodeOf(code.CodeInvalidParams))
		return
	}
	//内部会创建会话并发送消息，并会将AI回答、当前会话返回
	session_id, aiInformation, code_ := session.CreateSessionAndSendMessage(userName, req.UserQuestion, req.ModelType, req.DocumentIDs)

	if code_ != code.CodeSuccess {
		c.JSON(http.StatusOK, res.CodeOf(code_))
		return
	}

	res.Success()
	res.AiInformation = aiInformation
	res.SessionID = session_id
	c.JSON(http.StatusOK, res)
}

// CreateStreamSessionAndSendMessage 先返回会话 ID，再流式推送回答。
func CreateStreamSessionAndSendMessage(c *gin.Context) {
	req := new(CreateSessionAndSendMessageRequest)
	userName := c.GetString("userName") // 由 JWT 中间件写入，不从请求体读取身份。
	if err := c.ShouldBindJSON(req); err != nil {
		c.JSON(http.StatusOK, gin.H{"error": "Invalid parameters"})
		return
	}

	// SSE 需要保持长连接，并要求反向代理不要缓冲实时片段。
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("Access-Control-Allow-Origin", "*")
	c.Header("X-Accel-Buffering", "no") // 请求兼容代理关闭响应缓冲；并非浏览器缓存控制。

	// 先创建会话并立即把 sessionId 下发给前端，随后再开始流式输出
	sessionID, code_ := session.CreateStreamSessionOnly(userName, req.UserQuestion, req.ModelType)
	if code_ != code.CodeSuccess {
		c.Writer.WriteString("data: {\"error\": \"Failed to create session\"}\n\n")
		c.Writer.Flush()
		return
	}

	// 先把 sessionId 通过 data 事件发送给前端，前端据此绑定当前会话，侧边栏即可出现新标签
	c.Writer.WriteString(fmt.Sprintf("data: {\"sessionId\": \"%s\"}\n\n", sessionID))
	c.Writer.Flush()

	// 然后开始把本次回答进行流式发送（包含最后的 [DONE]）
	code_ = session.StreamMessageToExistingSession(userName, sessionID, req.UserQuestion, req.ModelType, http.ResponseWriter(c.Writer), req.DocumentIDs)
	if code_ != code.CodeSuccess {
		c.Writer.WriteString("data: {\"error\": \"Failed to send message\"}\n\n")
		c.Writer.Flush()
		return
	}
}

// ChatSend 处理已有会话的同步聊天请求。
func ChatSend(c *gin.Context) {
	req := new(ChatSendRequest)
	res := new(ChatSendResponse)
	userName := c.GetString("userName") // 由 JWT 中间件写入，不从请求体读取身份。
	if err := c.ShouldBindJSON(req); err != nil {
		c.JSON(http.StatusOK, res.CodeOf(code.CodeInvalidParams))
		return
	}
	// 发送消息，并会将AI回答返回
	aiInformation, code_ := session.ChatSend(userName, req.SessionID, req.UserQuestion, req.ModelType, req.DocumentIDs)

	if code_ != code.CodeSuccess {
		c.JSON(http.StatusOK, res.CodeOf(code_))
		return
	}

	res.Success()
	res.AiInformation = aiInformation
	c.JSON(http.StatusOK, res)
}

// ChatStreamSend 处理已有会话的流式聊天请求。
func ChatStreamSend(c *gin.Context) {
	req := new(ChatSendRequest)
	userName := c.GetString("userName") // 由 JWT 中间件写入，不从请求体读取身份。
	if err := c.ShouldBindJSON(req); err != nil {
		c.JSON(http.StatusOK, gin.H{"error": "Invalid parameters"})
		return
	}

	// SSE 需要保持长连接，并要求反向代理不要缓冲实时片段。
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("Access-Control-Allow-Origin", "*")
	c.Header("X-Accel-Buffering", "no") // 请求兼容代理关闭响应缓冲；并非浏览器缓存控制。

	code_ := session.ChatStreamSend(userName, req.SessionID, req.UserQuestion, req.ModelType, http.ResponseWriter(c.Writer), req.DocumentIDs)
	if code_ != code.CodeSuccess {
		c.Writer.WriteString("data: {\"error\": \"Failed to send message\"}\n\n")
		c.Writer.Flush()
		return
	}

}

// ChatHistory 返回当前会话的内存消息历史。
func ChatHistory(c *gin.Context) {
	req := new(ChatHistoryRequest)
	res := new(ChatHistoryResponse)
	userName := c.GetString("userName") // 由 JWT 中间件写入，不从请求体读取身份。
	if err := c.ShouldBindQuery(req); err != nil {
		c.JSON(http.StatusOK, res.CodeOf(code.CodeInvalidParams))
		return
	}
	history, code_ := session.GetChatHistory(userName, req.SessionID)
	if code_ != code.CodeSuccess {
		c.JSON(http.StatusOK, res.CodeOf(code_))
		return
	}

	res.Success()
	res.History = history
	c.JSON(http.StatusOK, res)
}
