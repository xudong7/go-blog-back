package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/xudong7/go-blog-back/internal/models"
	"github.com/xudong7/go-blog-back/internal/services"
	"github.com/xudong7/go-blog-back/internal/utils"
	"github.com/xudong7/go-blog-back/pkg/response"
)

type UserHandler struct {
	userService  *services.UserService
	emailService *services.EmailService
}

func NewUserHandler(userService *services.UserService,
	emailService *services.EmailService) *UserHandler {
	return &UserHandler{
		userService:  userService,
		emailService: emailService,
	}
}

/*
用戶注冊
POST /api/v1/auth/register

	{
		"email": "<user_email>"
	}
*/
func (h *UserHandler) RegisterUser(ctx *gin.Context) {
	// 綁定數據
	var user models.RegisterUserRequest
	if err := ctx.ShouldBindJSON(&user); err != nil {
		response.BadRequest(ctx, "Invalid request data")
		return
	}

	// 調用 emailService 發送驗證郵件
	if err := h.emailService.SendVerificationEmail(user.Email); err != nil {
		response.InternalServerError(ctx, "Failed to send verification email")
		return
	}

	// 發送成功
	response.Success(ctx, "Verification email sent successfully, please check your inbox")
}

/*
用戶注冊驗證
POST /api/v1/auth/verify

	{
		"email": "<user_email>",
		"password": "<user_password>",
		"code": "<code>"
	}
*/
func (h *UserHandler) VerifyEmail(ctx *gin.Context) {
	// 綁定數據
	var verifyRequest models.VerifyEmailRequest
	if err := ctx.ShouldBindJSON(&verifyRequest); err != nil {
		response.BadRequest(ctx, "Invalid request data")
		return
	}

	// 檢查驗證碼是否正確
	if err := h.emailService.VerifyEmail(verifyRequest.Email, verifyRequest.Password, verifyRequest.Code); err != nil {
		response.BadRequest(ctx, "Invalid verification code or email")
		return
	}

	// 驗證成功，進行用戶創建
	user := &models.User{
		Email:    verifyRequest.Email,
		Password: verifyRequest.Password,
	}

	if err := h.userService.CreateUser(user); err != nil {
		response.InternalServerError(ctx, "Failed to create user")
		return
	}

	response.Success(ctx, "User registered successfully")
}

/*
用戶登錄
POST /api/v1/auth/login

	{
		"email": "<user_email>",
		"password": "<user_password>",
	}
*/
func (h *UserHandler) LoginUser(ctx *gin.Context) {
	// 綁定數據
	var loginRequest models.LoginUserRequest
	if err := ctx.ShouldBindJSON(&loginRequest); err != nil {
		response.BadRequest(ctx, "Invalid request data")
		return
	}

	// 用戶登錄 得到 token
	result, err := h.userService.LoginUser(loginRequest.Email, loginRequest.Password)
	if err != nil || result == nil {
		response.InternalServerError(ctx, "Failed to login")
		return
	}

	// 返回登錄響應
	response.Success(ctx, result)
}

/*
用戶登出
POST /api/v1/auth/logout
*/
func (h *UserHandler) LogoutUser(ctx *gin.Context) {
	// 獲取用戶上下文信息
	userContextInfo := utils.GetUserContextInfo(ctx)
	if userContextInfo == nil || userContextInfo.UserID <= 0 {
		response.Unauthorized(ctx, "User not authenticated")
		return
	}

	// 用戶登出
	if err := h.userService.LogoutUser(utils.IntToString(userContextInfo.UserID)); err != nil {
		response.InternalServerError(ctx, "Failed to logout")
		return
	}

	// 返回登出成功響應
	response.Success(ctx, "User logged out successfully")
}

/*
獲取登錄用戶信息
GET /api/v1/users
*/
func (h *UserHandler) GetUserProfile(ctx *gin.Context) {
	// 獲取用戶上下文信息
	userContextInfo := utils.GetUserContextInfo(ctx)
	if userContextInfo == nil || userContextInfo.UserID <= 0 {
		response.Unauthorized(ctx, "User not authenticated")
		return
	}

	// 獲取用戶信息
	user, err := h.userService.GetUser(utils.IntToString(userContextInfo.UserID))
	if err != nil || user == nil {
		response.InternalServerError(ctx, "Failed to retrieve user information")
		return
	}

	// 格式化返回數據
	returnUserResponse := models.ReturnUserResponse{
		ID:        user.ID,
		Email:     user.Email,
		Username:  user.Username,
		Bio:       user.Bio,
		Avatar:    user.Avatar,
		Role:      user.Role,
		Status:    user.Status,
		CreatedAt: user.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt: user.UpdatedAt.Format("2006-01-02 15:04:05"),
	}

	response.Success(ctx, returnUserResponse)
}
