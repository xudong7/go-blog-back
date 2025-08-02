package routes

import (
	"go-blog-back/internal/handlers"

	"github.com/gin-gonic/gin"
)

func UserRoute(r *gin.Engine) {
	v1Group := r.Group("/api/v1")
	{
		v1Group.GET("/users/:id", handlers.GetUserByID) // 获取用户信息
	}
}
