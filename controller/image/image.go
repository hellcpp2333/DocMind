package image

import (
	"DocMind/common/code"
	"DocMind/controller"
	"DocMind/service/image"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type (
	// RecognizeImageResponse 返回分类模型的标签，而不是生成式模型对图片的自然语言描述。
	RecognizeImageResponse struct {
		ClassName string `json:"class_name,omitempty"` // ImageNet 类别标签。
		controller.Response
	}
)

// RecognizeImage 从 multipart/form-data 的 image 字段取图片，调用分类服务并返回类别名。
// 该函数本身不校验 JWT，鉴权由注册它的路由组中间件完成。
func RecognizeImage(c *gin.Context) {
	res := new(RecognizeImageResponse)
	file, err := c.FormFile("image")
	if err != nil {
		log.Println("FormFile fail ", err)
		c.JSON(http.StatusOK, res.CodeOf(code.CodeInvalidParams))
		return
	}

	className, err := image.RecognizeImage(file)
	if err != nil {
		log.Println("RecognizeImage fail ", err)
		c.JSON(http.StatusOK, res.CodeOf(code.CodeServerBusy))
		return
	}

	res.Success()
	res.ClassName = className
	c.JSON(http.StatusOK, res)
}
