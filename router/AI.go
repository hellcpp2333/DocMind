package router

import (
	"DocMind/controller/session"
	"DocMind/controller/tts"

	"github.com/gin-gonic/gin"
)

// AIRouter 注册会话、SSE 聊天和异步语音接口；传入组应已挂载 JWT 鉴权。
// 此函数只绑定处理器，不校验模型服务或语音服务的可用性。
func AIRouter(r *gin.RouterGroup) {

	// 聊天相关接口
	{
		r.GET("/chat/sessions", session.GetUserSessionsByUserName)
		r.GET("/chat/history", session.ChatHistory)
		r.POST("/chat/send-new-session", session.CreateSessionAndSendMessage)
		r.POST("/chat/send", session.ChatSend)

		// 异步语音合成：先创建任务，再根据任务 ID 轮询状态。
		r.POST("/chat/tts", tts.CreateTTSTask)
		r.GET("/chat/tts/query", tts.QueryTTSTask)

		r.POST("/chat/send-stream-new-session", session.CreateStreamSessionAndSendMessage)
		r.POST("/chat/send-stream", session.ChatStreamSend)
	}

}
