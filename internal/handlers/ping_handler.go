package handlers

import (
	"go-blog-back/pkg/response"

	"github.com/gin-gonic/gin"
)

func PingCheck(c *gin.Context) {
	response.Success(c, "pong")
}
