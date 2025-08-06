package constants

var (
	// HTTP 消息
	SUCCESS_MESSAGE               = "Success"
	ERROR_MESSAGE                 = "Error"
	NOT_FOUND_MESSAGE             = "Not Found"
	BAD_REQUEST_MESSAGE           = "Bad Request"
	UNAUTHORIZED_MESSAGE          = "Unauthorized"
	FORBIDDEN_MESSAGE             = "Forbidden"
	INTERNAL_SERVER_ERROR_MESSAGE = "Internal Server Error"

	// 郵件相關常量
	VERIFICATION_EMAIL_SUBJECT = "驗證您的電子郵件"
	VERIFICATION_EMAIL_BODY    = "請使用以下驗證碼完成您的註冊：%s"

	// 用戶角色和狀態
	USER_ROLE_CODE       = 0 // 普通用戶
	ADMIN_ROLE_CODE      = 1 // 管理員
	DISABLED_STATUS_CODE = 0 // 未啟用
	ENABLED_STATUS_CODE  = 1 // 啟用

	// Redis 鍵前綴
	REDIS_VERIFICATION_CODE_PREFIX = "verification_code:"
	REDIS_AUTH_TOKEN_PREFIX        = "auth_token:"
)
