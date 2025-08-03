package handlers

import (
	"go-blog-back/internal/services"
	"go-blog-back/pkg/response"

	"github.com/gin-gonic/gin"
)

/*
获取登錄用戶的信息
GET /api/v1/users/profile
*/
func GetUserProfile(ctx *gin.Context) {
	// 从JWT上下文中获取用户ID
	userID, exists := ctx.Get("user_id")
	if !exists {
		response.Unauthorized(ctx)
		return
	}

	// 转换用户ID为int类型
	id, ok := userID.(float64)
	if !ok {
		response.InternalServerError(ctx)
		return
	}

	userService := services.GetUserService()
	user, err := userService.GetUserByID(ctx, int(id))
	if err != nil {
		response.InternalServerError(ctx)
		return
	}

	response.Success(ctx, user)
}
