package routes

import (
	"github.com/gin-gonic/gin"
)

func InitRoutes(r *gin.Engine) {
	// Add other routes here as needed
	UserRoute(r)
}
