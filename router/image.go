package router

import (
	"DocMind/controller/image"

	"github.com/gin-gonic/gin"
)

// ImageRouter 注册图片分类上传接口；鉴权依赖调用方提供的路由组。
func ImageRouter(r *gin.RouterGroup) {

	r.POST("/recognize", image.RecognizeImage)
}
