package routes

import (
	"go-blog-back/internal/handlers"

	"github.com/gin-gonic/gin"
)

func AuthRoute(r *gin.Engine) {
	v1Group := r.Group("/api/v1")
	{
		v1Group.POST("/auth/login", handlers.Login)
		v1Group.POST("/auth/register", handlers.Register)
		v1Group.POST("/auth/verify", handlers.VerifyEmail)
		v1Group.POST("/auth/logout", handlers.Logout)
	}
}
