package handlers

import (
	"go-blog-back/internal/services"
	"go-blog-back/pkg/response"

	"github.com/gin-gonic/gin"
)

/*
用户注册
api文档：https://xxxxxxxxx
POST /api/v1/auth/register

	{
		"username": "example",
		"email": "example@example.com",
		"password": "password123",
	}
*/
func Register(c *gin.Context) {
	var req services.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request data")
		return
	}

	authService := services.GetAuthService()
	result, err := authService.RegisterUser(c, &req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, result)
}

/*
验证邮箱验证码
api文档：https://xxxxxxxxx
POST /api/v1/auth/verify

	{
		"username": "example",
		"email": "example@example.com",
		"password": "password123",
		"code": "123456"
	}
*/
func VerifyEmail(c *gin.Context) {
	var req services.VerifyEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request data")
		return
	}

	authService := services.GetAuthService()
	result, err := authService.VerifyEmail(c, &req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, result)
}

/*
用户登录
api文档：https://xxxxxxxxx
POST /api/v1/auth/login

	{
		"username": "example",
		"password": "password123"
	}
*/
func Login(c *gin.Context) {
	var req services.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request data")
		return
	}

	authService := services.GetAuthService()
	result, err := authService.LoginUser(c, &req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, result)
}

/*
用户登出
api文档：https://xxxxxxxxx
POST /api/v1/auth/logout
*/
func Logout(c *gin.Context) {
	// TODO: 实现登出逻辑（令牌黑名单）
	response.Success(c, map[string]string{"message": "Logout successful"})
}
