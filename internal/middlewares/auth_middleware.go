package middlewares

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/xudong7/go-blog-back/internal/models"
	"github.com/xudong7/go-blog-back/internal/utils"
	"github.com/xudong7/go-blog-back/pkg/constants"
	"github.com/xudong7/go-blog-back/pkg/response"
)

// 鑒權中間件
func AuthMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		authHeader := ctx.GetHeader("Authorization")
		if authHeader == "" {
			response.Unauthorized(ctx, "Authorization header is required")
			ctx.Abort()
			return
		}

		// 抽取出 token
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == authHeader {
			response.Unauthorized(ctx, "Bearer token required")
			ctx.Abort()
			return
		}

		// 驗證 JWT token
		token, err := utils.ValidateJWTToken(tokenString)
		if err != nil {
			response.Unauthorized(ctx, "Invalid or expired token")
			ctx.Abort()
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok || !token.Valid {
			response.Unauthorized(ctx, "Invalid token claims")
			ctx.Abort()
			return
		}

		// 檢查 Redis 中是否存在用戶 token
		if err := utils.CheckUserNotLogout(tokenString, utils.IntToString(int(claims["user_id"].(float64)))); err != nil {
			response.Unauthorized(ctx, err.Error())
			ctx.Abort()
			return
		}

		// 獲取用戶信息並存入上下文
		userInfo := models.UserContextInfo{
			UserID: int(claims["user_id"].(float64)),
			Email:  claims["email"].(string),
			Role:   int(claims["role"].(float64)),
		}

		ctx.Set("user_context_info", userInfo)
		ctx.Next()
	}
}

// 只允許特定角色訪問
func RequireRole(role int) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		userInfo := utils.GetUserContextInfo(ctx)
		if userInfo.Role != role {
			response.Forbidden(ctx, "Insufficient permissions")
			ctx.Abort()
			return
		}

		ctx.Next()
	}
}

// 只允許管理員角色訪問
func RequireAdminRole() gin.HandlerFunc {
	return RequireRole(constants.ADMIN_ROLE_CODE)
}
