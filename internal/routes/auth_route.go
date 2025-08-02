package routes

import (
	"go-blog-back/internal/handlers"

	"github.com/gin-gonic/gin"
)

func AuthRoute(r *gin.Engine) {
	v1Group := r.Group("/api/v1")
	{
		v1Group.POST("/auth/login", handlers.Login)        // 用户登录
		v1Group.POST("/auth/register", handlers.Register)  // 用户注册
		v1Group.POST("/auth/verify", handlers.VerifyEmail) // 验证邮箱
		v1Group.POST("/auth/logout", handlers.Logout)      // 用户登出
	}
}
