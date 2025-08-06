package utils

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/spf13/viper"
	"gopkg.in/gomail.v2"
)

// 生成6位數字驗證碼
func GenerateVerificationCode() (string, error) {
	code := fmt.Sprintf("%06d", rand.Intn(1000000))
	return code, nil
}

// 獲取驗證碼過期時間
func GetVerificationCodeExpiration() time.Duration {
	// 從配置文件中獲取驗證碼過期時間
	expiration := viper.GetDuration("email.verification_code_expiration")
	if expiration <= 0 {
		// 如果配置文件中沒有設置，默認為 5 分鐘
		expiration = 5 * time.Minute
	}
	return expiration
}

// 發送郵件
func SendEmail(to, subject, body string) error {
	// 從配置文件中獲取 SMTP 配置
	smtpHost := viper.GetString("email.smtp.host")
	smtpPort := viper.GetInt("email.smtp.port")
	smtpUser := viper.GetString("email.smtp.user")
	smtpPassword := viper.GetString("email.smtp.password")

	// 創建郵件
	m := gomail.NewMessage()
	m.SetHeader("From", smtpUser)
	m.SetHeader("To", to)
	m.SetHeader("Subject", subject)
	m.SetBody("text/html", body)

	// 創建郵件發送器
	d := gomail.NewDialer(smtpHost, smtpPort, smtpUser, smtpPassword)

	// 發送郵件
	if err := d.DialAndSend(m); err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	return nil
}
