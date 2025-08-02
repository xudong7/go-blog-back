package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go-blog-back/pkg/constants"
)

type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:    constants.SUCCESS_CODE,
		Message: constants.SUCCESS_MESSAGE,
		Data:    data,
	})
}

func NotFound(c *gin.Context) {
	c.JSON(http.StatusNotFound, Response{
		Code:    constants.NOT_FOUND_CODE,
		Message: constants.NOT_FOUND_MESSAGE,
	})
}

func BadRequest(c *gin.Context, message string) {
	c.JSON(http.StatusBadRequest, Response{
		Code:    constants.BAD_REQUEST_CODE,
		Message: message,
	})
}

func Unauthorized(c *gin.Context) {
	c.JSON(http.StatusUnauthorized, Response{
		Code:    constants.UNAUTHORIZED_CODE,
		Message: constants.UNAUTHORIZED_MESSAGE,
	})
}

func Forbidden(c *gin.Context) {
	c.JSON(http.StatusForbidden, Response{
		Code:    constants.FORBIDDEN_CODE,
		Message: constants.FORBIDDEN_MESSAGE,
	})
}

func InternalServerError(c *gin.Context) {
	c.JSON(http.StatusInternalServerError, Response{
		Code:    constants.INTERNAL_SERVER_ERROR_CODE,
		Message: constants.INTERNAL_SERVER_ERROR_MESSAGE,
	})
}

func Error(c *gin.Context, code int, message string) {
	c.JSON(http.StatusOK, Response{
		Code:    code,
		Message: message,
	})
}

func ErrorWithData(c *gin.Context, code int, message string, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:    code,
		Message: message,
		Data:    data,
	})
}
