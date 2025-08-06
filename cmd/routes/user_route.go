package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/xudong7/go-blog-back/internal/db"
	"github.com/xudong7/go-blog-back/internal/handlers"
	"github.com/xudong7/go-blog-back/internal/repositories"
	"github.com/xudong7/go-blog-back/internal/services"
	"github.com/xudong7/go-blog-back/pkg/logger"
	"go.uber.org/zap"
)

func UserRoute(r *gin.Engine) {
	mysqlConn, err := db.GetMysqlConn()
	if err != nil {
		logger.Logger.Error("Failed to connect to MySQL", zap.Error(err))
	}
	redisConn, err := db.GetRedisConn()
	if err != nil {
		logger.Logger.Error("Failed to connect to Redis", zap.Error(err))
	}

	userRepo := repositories.NewUserRepository(mysqlConn, redisConn)
	userService := services.NewUserService(userRepo)
	emailService := services.NewEmailService(redisConn)
	userHandler := handlers.NewUserHandler(userService, emailService)

	v1 := r.Group("/api/v1")
	{
		user := v1.Group("/users")
		{
			user.GET("/", userHandler.GetUserProfile)
		}

		auth := v1.Group("/auth")
		{
			auth.POST("/verify", userHandler.VerifyEmail)
			auth.POST("/register", userHandler.RegisterUser)
		}
	}
}
