package scheduler

import (
	"time"
)

// Job represents a compute job
type Job struct {
	ID            int64      `json:"id" xorm:"'id' pk autoincr"`
	UserID        int64      `json:"user_id" xorm:"notnull index"`
	Name          string     `json:"name" xorm:"varchar(100) notnull"`
	Description   string     `json:"description,omitempty" xorm:"text"`
	Image         string     `json:"image" xorm:"varchar(255) notnull"`
	Command       string     `json:"command,omitempty" xorm:"text"`
	GPUModel      string     `json:"gpu_model" xorm:"varchar(50)"`
	GPUCount      int        `json:"gpu_count" xorm:"notnull default 1"`
	CPUCores      int        `json:"cpu_cores" xorm:"notnull default 1"`
	Memory        int        `json:"memory" xorm:"notnull default 1"` // in GB
	Storage       int        `json:"storage" xorm:"notnull default 10"` // in GB
	EnvVars       string     `json:"env_vars,omitempty" xorm:"text"` // JSON object
	Status        string     `json:"status" xorm:"varchar(20) notnull default 'pending'"`
	Priority      int        `json:"priority" xorm:"notnull default 0"`
	ResourceID    *int64     `json:"resource_id,omitempty" xorm:"index"`
	StartedAt     *time.Time `json:"started_at,omitempty"`
	CompletedAt   *time.Time `json:"completed_at,omitempty"`
	ExitCode      *int       `json:"exit_code,omitempty"`
	ErrorMessage  string     `json:"error_message,omitempty" xorm:"text"`
	TotalCost     float64    `json:"total_cost" xorm:"decimal(20,4) default 0"`
	CreatedAt     time.Time  `json:"created_at" xorm:"created"`
	UpdatedAt     time.Time  `json:"updated_at" xorm:"updated"`
}

// TableName returns the table name
func (Job) TableName() string {
	return "jobs"
}

// JobStatus represents job status
type JobStatus string

const (
	JobStatusPending   JobStatus = "pending"
	JobStatusQueued    JobStatus = "queued"
	JobStatusRunning   JobStatus = "running"
	JobStatusCompleted JobStatus = "completed"
	JobStatusFailed    JobStatus = "failed"
	JobStatusCancelled JobStatus = "cancelled"
)

// JobLog represents job logs
type JobLog struct {
	ID        int64     `json:"id" xorm:"'id' pk autoincr"`
	JobID     int64     `json:"job_id" xorm:"notnull index"`
	Content   string    `json:"content" xorm:"text"`
	LogType   string    `json:"log_type" xorm:"varchar(20)"` // stdout, stderr
	CreatedAt time.Time `json:"created_at" xorm:"created"`
}

// TableName returns the table name
func (JobLog) TableName() string {
	return "job_logs"
}
