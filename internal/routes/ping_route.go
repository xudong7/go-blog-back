package routes

import (
	"go-blog-back/internal/handlers"

	"github.com/gin-gonic/gin"
)

func PingRoute(r *gin.Engine) {
	v1Group := r.Group("/api/v1")
	{
		v1Group.GET("/ping", handlers.PingCheck) // 健康检查
	}
}
