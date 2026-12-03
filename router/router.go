package router

import (
	"DocMind/middleware/jwt"
	"github.com/gin-gonic/gin"
)

// NewRouter builds the HTTP handler tree. It does not open external resources,
// which keeps route tests independent of MySQL, Redis, Kafka, and AI APIs.
func NewRouter() *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	enterRouter := r.Group("/api/v1")
	RegisterUserRouter(enterRouter.Group("/user"))

	aiGroup := enterRouter.Group("/AI")
	aiGroup.Use(jwt.Auth())
	AIRouter(aiGroup)

	imageGroup := enterRouter.Group("/image")
	imageGroup.Use(jwt.Auth())
	ImageRouter(imageGroup)

	fileGroup := enterRouter.Group("/file")
	fileGroup.Use(jwt.Auth())
	FileRouter(fileGroup)

	return r
}

// InitRouter is retained for existing callers.
func InitRouter() *gin.Engine {
	return NewRouter()
}
