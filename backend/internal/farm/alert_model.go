package farm

import "time"

// ===== 告警规则 =====

type AlertRule struct {
	ID           int64     `json:"id" xorm:"'id' pk autoincr"`
	Name         string    `json:"name" xorm:"varchar(200) notnull"`
	Type         string    `json:"type" xorm:"varchar(50) notnull index"`
	Enabled      bool      `json:"enabled" xorm:"default true"`
	FarmID       int64     `json:"farm_id" xorm:"'farm_id' default 0"`
	Severity     string    `json:"severity" xorm:"varchar(20) default 'warning'"`
	Condition    string    `json:"condition" xorm:"text"`
	NotifyEmails string    `json:"notify_emails" xorm:"text"`
	WebhookURL   string    `json:"webhook_url" xorm:"'webhook_url' varchar(500)"`
	Cooldown     int       `json:"cooldown" xorm:"default 300"`
	CreatedAt    time.Time `json:"created_at" xorm:"created"`
	UpdatedAt    time.Time `json:"updated_at" xorm:"updated"`
}

func (AlertRule) TableName() string { return "farm_alert_rules" }

type AlertRuleType string

const (
	AlertTypeHashrateDrop AlertRuleType = "hashrate_drop"
	AlertTypeTempHigh     AlertRuleType = "temp_high"
	AlertTypeMinerOffline AlertRuleType = "miner_offline"
	AlertTypeFanAbnormal  AlertRuleType = "fan_abnormal"
	AlertTypeAgentOffline AlertRuleType = "agent_offline"
	AlertTypeMinerError   AlertRuleType = "miner_error"
)

type AlertSeverity string

const (
	AlertSeverityInfo     AlertSeverity = "info"
	AlertSeverityWarning  AlertSeverity = "warning"
	AlertSeverityCritical AlertSeverity = "critical"
)

// AlertCondition is the JSON structure stored in AlertRule.Condition
type AlertCondition struct {
	Metric     string  `json:"metric"`
	Operator   string  `json:"operator"`
	Threshold  float64 `json:"threshold"`
	Duration   int     `json:"duration"`
	Percentage float64 `json:"percentage"`
}

// ===== 告警记录 =====

type AlertRecord struct {
	ID              int64      `json:"id" xorm:"'id' pk autoincr"`
	RuleID          int64      `json:"rule_id" xorm:"'rule_id' notnull index"`
	RuleName        string     `json:"rule_name" xorm:"varchar(200)"`
	AlertType       string     `json:"alert_type" xorm:"varchar(50) index"`
	Severity        string     `json:"severity" xorm:"varchar(20)"`
	FarmID          int64      `json:"farm_id" xorm:"'farm_id' default 0"`
	MinerResourceID int64      `json:"miner_resource_id" xorm:"'miner_resource_id' default 0 index"`
	MinerIP         string     `json:"miner_ip" xorm:"'miner_ip' varchar(50)"`
	AgentID         string     `json:"agent_id" xorm:"'agent_id' varchar(50)"`
	Message         string     `json:"message" xorm:"text"`
	Detail          string     `json:"detail" xorm:"text"`
	Status          string     `json:"status" xorm:"varchar(20) default 'active' index"`
	AcknowledgedBy  string     `json:"acknowledged_by" xorm:"varchar(100)"`
	AcknowledgedAt  *time.Time `json:"acknowledged_at"`
	ResolvedAt      *time.Time `json:"resolved_at"`
	NotifiedAt      *time.Time `json:"notified_at"`
	CreatedAt       time.Time  `json:"created_at" xorm:"created"`
}

func (AlertRecord) TableName() string { return "farm_alert_records" }

type AlertStatus string

const (
	AlertStatusActive       AlertStatus = "active"
	AlertStatusAcknowledged AlertStatus = "acknowledged"
	AlertStatusResolved     AlertStatus = "resolved"
)
