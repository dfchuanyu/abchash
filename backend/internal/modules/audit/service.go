package audit

import (
	"context"
	"encoding/json"

	"cloud-platform/backend/internal/shared/db"
)

// Service handles audit logging
type Service struct{}

// NewService creates a new audit service
func NewService() *Service {
	return &Service{}
}

// LogEntry creates a new audit log entry
func (s *Service) LogEntry(ctx context.Context, log *Log) error {
	_, err := db.Engine().Insert(log)
	return err
}

// LogAction is a helper to create audit logs
func LogAction(ctx context.Context, userID *int64, action, resource string, resourceID int64, oldValue, newValue interface{}, ip, userAgent string) {
	service := NewService()

	log := &Log{
		UserID:     userID,
		Action:     action,
		Resource:   resource,
		ResourceID: resourceID,
		IPAddress:  ip,
		UserAgent:  userAgent,
		Status:     StatusSuccess,
	}

	if oldValue != nil {
		data, _ := json.Marshal(oldValue)
		log.OldValue = string(data)
	}

	if newValue != nil {
		data, _ := json.Marshal(newValue)
		log.NewValue = string(data)
	}

	service.LogEntry(ctx, log)
}

// ListQuery represents list audit logs query
type ListQuery struct {
	Page       int    `form:"page,default=1"`
	PageSize   int    `form:"page_size,default=50"`
	UserID     int64  `form:"user_id"`
	Action     string `form:"action"`
	Resource   string `form:"resource"`
	StartDate  string `form:"start_date"`
	EndDate    string `form:"end_date"`
}

// List lists audit logs
func (s *Service) List(ctx context.Context, query ListQuery) ([]*Log, int64, error) {
	logs := make([]*Log, 0)
	session := db.Engine().NewSession()
	defer session.Close()

	if query.UserID > 0 {
		session = session.Where("user_id = ?", query.UserID)
	}
	if query.Action != "" {
		session = session.Where("action = ?", query.Action)
	}
	if query.Resource != "" {
		session = session.Where("resource = ?", query.Resource)
	}
	if query.StartDate != "" {
		session = session.Where("created_at >= ?", query.StartDate)
	}
	if query.EndDate != "" {
		session = session.Where("created_at <= ?", query.EndDate)
	}

	total, err := session.
		Desc("created_at").
		Limit(query.PageSize, (query.Page-1)*query.PageSize).
		FindAndCount(&logs)

	return logs, total, err
}
