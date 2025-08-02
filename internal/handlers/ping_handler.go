package handlers

import (
	"go-blog-back/pkg/response"

	"github.com/gin-gonic/gin"
)

/*
PingCheck 用于检查API是否正常工作
GET /api/v1/ping
*/
func PingCheck(c *gin.Context) {
	response.Success(c, "pong")
}
