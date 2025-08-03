package middlewares

import (
	"go-blog-back/internal/services"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware JWT認證中間件
// 從請求頭中提取Authorization token，解析JWT並驗證用戶身份
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 從請求頭獲取Authorization token
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    401,
				"message": "Authorization header is required",
				"data":    nil,
			})
			c.Abort()
			return
		}

		// 檢查token格式是否為Bearer token
		tokenString := authHeader
		if strings.HasPrefix(authHeader, "Bearer ") {
			tokenString = authHeader[7:] // 移除"Bearer "前綴
		}

		// 驗證JWT token
		authService := services.GetAuthService()
		claims, err := authService.ValidateToken(tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    401,
				"message": "Invalid or expired token",
				"data":    nil,
			})
			c.Abort()
			return
		}

		// 將用戶信息存儲到上下文中，供後續處理使用
		c.Set("user_id", claims["user_id"])
		c.Set("username", claims["username"])
		c.Set("email", claims["email"])
		c.Set("role", claims["role"])
		c.Set("status", claims["status"])

		// 繼續處理請求
		c.Next()
	}
}

// OptionalAuthMiddleware 可選的JWT認證中間件
// 用於某些可以匿名訪問但有登錄用戶時提供更好體驗的接口
func OptionalAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			// 沒有Authorization頭，直接繼續處理
			c.Next()
			return
		}

		// 檢查token格式是否為Bearer token
		tokenString := authHeader
		if strings.HasPrefix(authHeader, "Bearer ") {
			tokenString = authHeader[7:]
		}

		// 驗證JWT token
		authService := services.GetAuthService()
		claims, err := authService.ValidateToken(tokenString)
		if err != nil {
			// token無效，但不阻止請求，只是不設置用戶信息
			c.Next()
			return
		}

		// 將用戶信息存儲到上下文中
		c.Set("user_id", claims["user_id"])
		c.Set("username", claims["username"])
		c.Set("email", claims["email"])
		c.Set("role", claims["role"])
		c.Set("status", claims["status"])

		// 繼續處理請求
		c.Next()
	}
}

// AdminOnlyMiddleware 管理員權限中間件
// 基於AuthMiddleware，額外檢查用戶是否為管理員
func AdminOnlyMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 先執行基本的JWT認證
		AuthMiddleware()(c)
		if c.IsAborted() {
			return
		}

		// 檢查用戶角色是否為管理員
		role, exists := c.Get("role")
		if !exists {
			c.JSON(http.StatusForbidden, gin.H{
				"code":    403,
				"message": "User role not found",
				"data":    nil,
			})
			c.Abort()
			return
		}

		// role為1表示管理員
		if roleFloat, ok := role.(float64); !ok || roleFloat != 1 {
			c.JSON(http.StatusForbidden, gin.H{
				"code":    403,
				"message": "Admin access required",
				"data":    nil,
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// GetCurrentUserFromContext 從Gin上下文中獲取當前用戶信息
// 輔助函數，供handler使用
func GetCurrentUserFromContext(c *gin.Context) (map[string]interface{}, bool) {
	userID, _ := c.Get("user_id")
	username, _ := c.Get("username")
	email, _ := c.Get("email")
	role, _ := c.Get("role")
	status, _ := c.Get("status")

	if userID == nil {
		return nil, false
	}

	return map[string]interface{}{
		"user_id":  userID,
		"username": username,
		"email":    email,
		"role":     role,
		"status":   status,
	}, true
}
