package handlers

import (
	"go-blog-back/internal/services"
	"go-blog-back/pkg/response"
	"strconv"

	"github.com/gin-gonic/gin"
)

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
