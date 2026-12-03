package router

import (
	"DocMind/controller/file"

	"github.com/gin-gonic/gin"
)

// FileRouter 注册知识库文档上传和状态查询接口；multipart 字段名由控制器约定为 file。
// 查询接口沿用项目既有的动作名加查询参数风格（如 /chat/tts/query?task_id=）。
func FileRouter(r *gin.RouterGroup) {
	r.POST("/upload", file.UploadRagFile)
	r.GET("/query", file.QueryRagDocument)
	r.GET("/list", file.ListRagDocuments)
}
