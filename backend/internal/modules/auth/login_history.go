package auth

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"cloud-platform/backend/internal/shared/db"
	"cloud-platform/backend/internal/shared/logger"
	"go.uber.org/zap"
)

type LoginHistory struct {
	ID        int64     `json:"id" xorm:"'id' pk autoincr"`
	UserID    int64     `json:"user_id" xorm:"'user_id' notnull index"`
	IP        string    `json:"ip" xorm:"'ip' varchar(50)"`
	UserAgent string    `json:"user_agent" xorm:"varchar(500)"`
	Area      string    `json:"area" xorm:"varchar(200)"`
	CreatedAt time.Time `json:"created_at" xorm:"created"`
}

func (LoginHistory) TableName() string { return "login_histories" }

func RecordLoginHistory(userID int64, ip, userAgent string) {
	area := resolveArea(ip)
	h := &LoginHistory{
		UserID:    userID,
		IP:        ip,
		UserAgent: userAgent,
		Area:      area,
	}
	if _, err := db.Engine().Insert(h); err != nil {
		logger.Error("record login history failed", zap.Error(err))
	}
}

func GetLoginHistories(userID int64, page, pageSize int) ([]*LoginHistory, int64, error) {
	var list []*LoginHistory
	total, err := db.Engine().Where("user_id = ?", userID).
		OrderBy("created_at DESC").
		Limit(pageSize, (page-1)*pageSize).
		FindAndCount(&list)
	return list, total, err
}

func resolveArea(ip string) string {
	if ip == "" || ip == "127.0.0.1" || ip == "::1" {
		return "Local"
	}

	resp, err := http.Get(fmt.Sprintf("http://ip-api.com/json/%s?fields=status,country,city", ip))
	if err != nil {
		return "Unknown"
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	var result struct {
		Status  string `json:"status"`
		Country string `json:"country"`
		City    string `json:"city"`
	}
	if err := json.Unmarshal(body, &result); err != nil || result.Status != "success" {
		return "Unknown"
	}
	if result.City != "" {
		return fmt.Sprintf("%s, %s", result.City, result.Country)
	}
	return result.Country
}
