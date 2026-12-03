package user

import (
	"net/http"

	"DocMind/common/code"
	"DocMind/controller"
	"DocMind/service/user"

	"github.com/gin-gonic/gin"
)

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResponse struct {
	controller.Response
	Token string `json:"token,omitempty"`
}

type RegisterRequest struct {
	Email    string `json:"email" binding:"required"`
	Captcha  string `json:"captcha"`
	Password string `json:"password"`
}

type RegisterResponse struct {
	controller.Response
	Token string `json:"token,omitempty"`
}

type CaptchaRequest struct {
	Email string `json:"email" binding:"required"`
}

type CaptchaResponse struct {
	controller.Response
}

func Login(c *gin.Context) {
	req := new(LoginRequest)
	res := new(LoginResponse)
	if err := c.ShouldBindJSON(req); err != nil {
		c.JSON(http.StatusOK, res.CodeOf(code.CodeInvalidParams))
		return
	}

	token, statusCode := user.Login(req.Username, req.Password)
	if statusCode != code.CodeSuccess {
		c.JSON(http.StatusOK, res.CodeOf(statusCode))
		return
	}

	res.Success()
	res.Token = token
	c.JSON(http.StatusOK, res)
}

func Register(c *gin.Context) {
	req := new(RegisterRequest)
	res := new(RegisterResponse)
	if err := c.ShouldBindJSON(req); err != nil {
		c.JSON(http.StatusOK, res.CodeOf(code.CodeInvalidParams))
		return
	}

	token, statusCode := user.Register(req.Email, req.Password, req.Captcha)
	if statusCode != code.CodeSuccess {
		c.JSON(http.StatusOK, res.CodeOf(statusCode))
		return
	}

	res.Success()
	res.Token = token
	c.JSON(http.StatusOK, res)
}

func HandleCaptcha(c *gin.Context) {
	req := new(CaptchaRequest)
	res := new(CaptchaResponse)
	if err := c.ShouldBindJSON(req); err != nil {
		c.JSON(http.StatusOK, res.CodeOf(code.CodeInvalidParams))
		return
	}

	statusCode := user.SendCaptcha(req.Email)
	if statusCode != code.CodeSuccess {
		c.JSON(http.StatusOK, res.CodeOf(statusCode))
		return
	}

	res.Success()
	c.JSON(http.StatusOK, res)
}
