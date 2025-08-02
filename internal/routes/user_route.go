package routes

import (
	"go-blog-back/internal/handlers"
	"go-blog-back/internal/middlewares"

	"github.com/gin-gonic/gin"
)

func UserRoute(r *gin.Engine) {
	v1Group := r.Group("/api/v1")
	{
		v1Group.GET("/users/profile", middlewares.AuthMiddleware(), handlers.GetUserProfile) // 获取用户信息 - 认证
	}
}
