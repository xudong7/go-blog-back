package handlers

import (
	"go-blog-back/internal/services"
	"go-blog-back/pkg/response"
	"strconv"

	"github.com/gin-gonic/gin"
)

/*
获取指定id的用户信息
GET /api/v1/users/:id
*/
func GetUserByID(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "Invalid user ID")
		return
	}

	user, err := services.GetUserByID(id)
	if err != nil {
		response.InternalServerError(ctx)
		return
	}

	response.Success(ctx, user)
}
