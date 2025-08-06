package utils

import (
	"github.com/gin-gonic/gin"
	"github.com/xudong7/go-blog-back/internal/models"
)

// 獲取用戶上下文信息
func GetUserContextInfo(ctx *gin.Context) *models.UserContextInfo {
	userInfo, exists := ctx.Get("user_context_info")
	if !exists {
		return &models.UserContextInfo{}
	}
	return userInfo.(*models.UserContextInfo)
}
