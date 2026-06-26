package mailer

import (
	"fmt"
	"os"
	"strconv"
	"sync"

	"cloud-platform/backend/internal/shared/logger"
	"go.uber.org/zap"
	"gopkg.in/gomail.v2"
)

var (
	dialer   *gomail.Dialer
	fromAddr string
	fromName string
	once     sync.Once
)

func Init() {
	once.Do(func() {
		host := getEnv("SMTP_HOST", "smtp.gmail.com")
		port, _ := strconv.Atoi(getEnv("SMTP_PORT", "587"))
		user := getEnv("SMTP_USERNAME", "")
		pass := getEnv("SMTP_PASSWORD", "")
		fromAddr = getEnv("SMTP_FROM_ADDR", user)
		fromName = getEnv("SMTP_FROM_NAME", "ABCHash")

		if user == "" || pass == "" {
			logger.Warn("SMTP not configured, emails will be logged only")
			return
		}

		dialer = gomail.NewDialer(host, port, user, pass)
		logger.Info("Mailer initialized", zap.String("host", host), zap.Int("port", port))
	})
}

func Send(to, subject, htmlBody string) error {
	if dialer == nil {
		logger.Info("EMAIL (not sent, SMTP not configured)",
			zap.String("to", to),
			zap.String("subject", subject),
		)
		return nil
	}

	m := gomail.NewMessage()
	m.SetAddressHeader("From", fromAddr, fromName)
	m.SetHeader("To", to)
	m.SetHeader("Subject", subject)
	m.SetBody("text/html", htmlBody)

	if err := dialer.DialAndSend(m); err != nil {
		logger.Error("send email failed", zap.Error(err), zap.String("to", to))
		return fmt.Errorf("send email: %w", err)
	}

	logger.Info("email sent", zap.String("to", to), zap.String("subject", subject))
	return nil
}

func SendAsync(to, subject, htmlBody string) {
	go func() {
		_ = Send(to, subject, htmlBody)
	}()
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
