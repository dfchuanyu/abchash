package resource

import (
	"time"
)

// Resource represents a GPU resource
type Resource struct {
	ID          int64     `json:"id" xorm:"'id' pk autoincr"`
	Name        string    `json:"name" xorm:"varchar(100) notnull"`
	GPUModel    string    `json:"gpu_model" xorm:"varchar(50) notnull"`
	GPUCount    int       `json:"gpu_count" xorm:"notnull"`
	GPUMemory   int       `json:"gpu_memory" xorm:"notnull"` // in GB
	CPUCores    int       `json:"cpu_cores" xorm:"notnull"`
	Memory      int       `json:"memory" xorm:"notnull"` // in GB
	Storage     int       `json:"storage" xorm:"notnull"` // in GB
	PricePerHour float64  `json:"price_per_hour" xorm:"decimal(10,4) notnull"`
	Status      string    `json:"status" xorm:"varchar(20) notnull default 'available'"`
	NodeID      string    `json:"node_id" xorm:"varchar(100)"`
	Region      string    `json:"region" xorm:"varchar(50)"`
	Tags        string    `json:"tags" xorm:"text"` // JSON array
	CreatedAt   time.Time `json:"created_at" xorm:"created"`
	UpdatedAt   time.Time `json:"updated_at" xorm:"updated"`
}

// TableName returns the table name
func (Resource) TableName() string {
	return "resources"
}

// ResourceStatus represents resource status
type ResourceStatus string

const (
	ResourceStatusAvailable   ResourceStatus = "available"
	ResourceStatusAllocated   ResourceStatus = "allocated"
	ResourceStatusMaintenance ResourceStatus = "maintenance"
	ResourceStatusOffline     ResourceStatus = "offline"
)

// ResourceAllocation represents a resource allocation
type ResourceAllocation struct {
	ID          int64     `json:"id" xorm:"'id' pk autoincr"`
	ResourceID  int64     `json:"resource_id" xorm:"notnull index"`
	JobID       int64     `json:"job_id" xorm:"notnull index"`
	UserID      int64     `json:"user_id" xorm:"notnull index"`
	AllocatedAt time.Time `json:"allocated_at" xorm:"notnull"`
	ReleasedAt  *time.Time `json:"released_at,omitempty"`
	Status      string    `json:"status" xorm:"varchar(20) notnull default 'active'"`
}

// TableName returns the table name
func (ResourceAllocation) TableName() string {
	return "resource_allocations"
}
