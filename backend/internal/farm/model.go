package farm

import (
	"crypto/rand"
	"encoding/hex"
	"time"
)

// ===== Agent =====

type Agent struct {
	ID             int64      `json:"id" xorm:"'id' pk autoincr"`
	AgentID        string     `json:"agent_id" xorm:"'agent_id' varchar(50) notnull unique index"`
	Name           string     `json:"name" xorm:"varchar(100)"`
	Region         string     `json:"region" xorm:"varchar(100)"`
	Token          string     `json:"token,omitempty" xorm:"varchar(128) unique index"`
	Status         string     `json:"status" xorm:"varchar(20) default 'offline'"`
	Version        string     `json:"version" xorm:"varchar(50)"`
	Hostname       string     `json:"hostname" xorm:"varchar(100)"`
	IP             string     `json:"ip" xorm:"'ip' varchar(50)"`
	OS             string     `json:"os" xorm:"'os' varchar(50)"`
	FarmCodes      string     `json:"farm_codes" xorm:"text"`
	MaxConcurrency int        `json:"max_concurrency" xorm:"default 20"`
	LastHeartbeat  *time.Time `json:"last_heartbeat"`
	CreatedAt      time.Time  `json:"created_at" xorm:"created"`
	UpdatedAt      time.Time  `json:"updated_at" xorm:"updated"`
}

func (Agent) TableName() string { return "farm_agents" }

// AgentLog stores agent runtime logs reported by the agent.
type AgentLog struct {
	ID        int64     `json:"id" xorm:"'id' pk autoincr"`
	AgentID   string    `json:"agent_id" xorm:"'agent_id' varchar(50) notnull index(idx_agent_time)"`
	Level     string    `json:"level" xorm:"varchar(20)"`
	Message   string    `json:"message" xorm:"text"`
	CreatedAt time.Time `json:"created_at" xorm:"created index(idx_agent_time)"`
}

func (AgentLog) TableName() string { return "farm_agent_logs" }

type AgentStatus string

const (
	AgentStatusOnline   AgentStatus = "online"
	AgentStatusOffline  AgentStatus = "offline"
	AgentStatusDisabled AgentStatus = "disabled"
)

// AgentFarm associates an agent with specific farms (many-to-many)
type AgentFarm struct {
	ID      int64 `json:"id" xorm:"'id' pk autoincr"`
	AgentID int64 `json:"agent_id" xorm:"'agent_id' notnull index"`
	FarmID  int64 `json:"farm_id" xorm:"'farm_id' notnull index"`
}

func (AgentFarm) TableName() string { return "farm_agent_farms" }

func GenerateAgentToken() string {
	b := make([]byte, 32)
	rand.Read(b)
	return "agt_" + hex.EncodeToString(b)
}

// ===== 矿场 =====

type Farm struct {
	ID        int64      `json:"id" xorm:"'id' pk autoincr"`
	Name      string     `json:"name" xorm:"varchar(100) notnull"`
	Code      string     `json:"code" xorm:"varchar(50) notnull unique index"`
	Location  string     `json:"location" xorm:"varchar(200)"`
	AgentID   string     `json:"agent_id" xorm:"'agent_id' varchar(50) index"`
	Username  string     `json:"username" xorm:"varchar(100)"`
	Password  string     `json:"-" xorm:"varchar(200)"`
	// 默认回退矿池（租赁/合约到期后切回）
	DefaultPoolURL  string `json:"default_pool_url" xorm:"varchar(500)"`
	DefaultPoolUser string `json:"default_pool_user" xorm:"varchar(200)"`
	DefaultPoolPass string `json:"-" xorm:"varchar(200)"` // JSON 不暴露密码
	DefaultPoolCoin string `json:"default_pool_coin" xorm:"varchar(50)"` // 默认池对应的币种/算法，写入 _bb_coin_type
	//
	Status    string     `json:"status" xorm:"varchar(20) notnull default 'running'"`
	DeletedAt *time.Time `json:"deleted_at,omitempty" xorm:"'deleted_at' index"`
	CreatedAt time.Time  `json:"created_at" xorm:"created"`
	UpdatedAt time.Time  `json:"updated_at" xorm:"updated"`
}

func (Farm) TableName() string { return "farms" }

type FarmStatus string

const (
	FarmStatusRunning FarmStatus = "running"
	FarmStatusStopped FarmStatus = "stopped"
)

// ===== 矿机品牌 =====

type MinerBrand struct {
	ID          int64     `json:"id" xorm:"'id' pk autoincr"`
	Code        string    `json:"code" xorm:"varchar(50) notnull unique index"`
	Name        string    `json:"name" xorm:"varchar(100) notnull"`
	Icon        string    `json:"icon" xorm:"varchar(500)"`
	AuthType    string    `json:"auth_type" xorm:"varchar(20) default 'digest'"`
	DefaultUser string    `json:"default_user" xorm:"varchar(100)"`
	DefaultPass string    `json:"default_pass" xorm:"varchar(100)"`
	APIProtocol string    `json:"api_protocol" xorm:"varchar(20) default 'cgi'"`
	DefaultPort int       `json:"default_port" xorm:"default 80"`
	Features    string    `json:"features" xorm:"text"`
	Description string    `json:"description" xorm:"text"`
	Status      string    `json:"status" xorm:"varchar(20) default 'active'"`
	CreatedAt   time.Time `json:"created_at" xorm:"created"`
	UpdatedAt   time.Time `json:"updated_at" xorm:"updated"`
}

func (MinerBrand) TableName() string { return "farm_miner_brands" }

type MinerBrandStatus string

const (
	MinerBrandActive   MinerBrandStatus = "active"
	MinerBrandInactive MinerBrandStatus = "inactive"
)

// ===== IP 段 =====

type IpRange struct {
	ID        int64     `json:"id" xorm:"'id' pk autoincr"`
	FarmID    int64     `json:"farm_id" xorm:"'farm_id' notnull index"`
	BaseIP    string    `json:"base_ip" xorm:"'base_ip' varchar(50) notnull"`
	BeginIP   string    `json:"begin_ip" xorm:"'begin_ip' varchar(50) notnull"`
	EndIP     string    `json:"end_ip" xorm:"'end_ip' varchar(50) notnull"`
	BrandCode string    `json:"brand_code" xorm:"varchar(50) index"`
	Remark    string    `json:"remark" xorm:"varchar(200)"`
	CreatedAt time.Time `json:"created_at" xorm:"created"`
}

func (IpRange) TableName() string { return "ip_ranges" }

// ===== 物理矿机资源 =====

type MinerResource struct {
	ID         int64  `json:"id" xorm:"'id' pk autoincr"`
	No         string `json:"no" xorm:"varchar(100) index"`
	Email      string `json:"email" xorm:"varchar(200)"`
	ContractNo string `json:"contract_no" xorm:"varchar(100) index"`
	FarmID     int64  `json:"farm_id" xorm:"'farm_id' notnull index"`
	Code       string `json:"code" xorm:"varchar(50)"`
	IP         string `json:"ip" xorm:"'ip' varchar(50)"`
	MAC        string `json:"mac" xorm:"'mac' varchar(50)"`
	Status     string `json:"status" xorm:"varchar(20) notnull default 'unbound' index"`
	// 运行数据
	GHs5s          float64    `json:"ghs5s" xorm:"'ghs5s' decimal(20,4) default 0"`
	GHsAv          float64    `json:"ghsav" xorm:"'ghsav' decimal(20,4) default 0"`
	Elapsed        int64      `json:"elapsed" xorm:"default 0"`
	ErrorCode      int        `json:"error_code" xorm:"default 0"`
	MinerConf      string     `json:"miner_conf" xorm:"text"`
	MinerAlgo      string     `json:"miner_algo" xorm:"varchar(50)"`
	CurrentVersion string     `json:"current_version" xorm:"varchar(50)"`
	HeartbeatTime  *time.Time `json:"heartbeat_time"`
	Brand          string     `json:"brand" xorm:"varchar(50) index"`
	// VolcMiner 扩展字段
	MinerType       string `json:"miner_type" xorm:"varchar(100)"`
	Hostname        string `json:"hostname" xorm:"varchar(100)"`
	Power           string `json:"power" xorm:"varchar(20)"`
	Voltage         string `json:"voltage" xorm:"varchar(20)"`
	Current         string `json:"current" xorm:"varchar(20)"`
	RunningMode     string `json:"running_mode" xorm:"varchar(20)"`
	CoinType        string `json:"coin_type" xorm:"varchar(20)"`
	Freq            string `json:"freq" xorm:"varchar(20)"`
	FirmwareVersion string `json:"firmware_version" xorm:"varchar(100)"`
	ChainInfo       string `json:"chain_info" xorm:"text"`
	FanInfo         string `json:"fan_info" xorm:"text"`
	PoolInfo        string `json:"pool_info" xorm:"text"`
	NetworkConf     string `json:"network_conf" xorm:"text"`
	CurrentConf     string `json:"current_conf" xorm:"text"`
	//
	CreatedAt time.Time `json:"created_at" xorm:"created"`
	UpdatedAt time.Time `json:"updated_at" xorm:"updated"`
}

func (MinerResource) TableName() string { return "farm_miner_resources" }

type MinerResourceStatus string

const (
	MinerResourceUnbound  MinerResourceStatus = "unbound"
	MinerResourceBound    MinerResourceStatus = "bound"
	MinerResourceOverdue  MinerResourceStatus = "overdue"
	MinerResourceUpgrade  MinerResourceStatus = "upgrade"
	MinerResourceMaintain MinerResourceStatus = "maintain"
	MinerResourceDownline MinerResourceStatus = "downline"
)

// ===== 矿机状态快照 =====

type MinerStatus struct {
	ID              int64   `json:"id" xorm:"'id' pk autoincr"`
	MinerResourceID int64   `json:"miner_resource_id" xorm:"'miner_resource_id' notnull index"`
	GHs5s           float64 `json:"ghs5s" xorm:"'ghs5s' decimal(20,4)"`
	GHsAv           float64 `json:"ghsav" xorm:"'ghsav' decimal(20,4)"`
	Accepted        int64   `json:"accepted" xorm:"default 0"`
	Rejected        int64   `json:"rejected" xorm:"default 0"`
	HW              int64   `json:"hw" xorm:"default 0"`
	Elapsed         int64   `json:"elapsed" xorm:"default 0"`
	PoolIndex       int     `json:"pool_index" xorm:"default 0"`
	MinerConf       string  `json:"miner_conf" xorm:"text"`
	// VolcMiner 扩展字段
	Power     string    `json:"power" xorm:"varchar(20)"`
	Voltage   string    `json:"voltage" xorm:"varchar(20)"`
	Current   string    `json:"current" xorm:"varchar(20)"`
	ChainInfo string    `json:"chain_info" xorm:"text"`
	FanInfo   string    `json:"fan_info" xorm:"text"`
	CreatedAt time.Time `json:"created_at" xorm:"created"`
}

func (MinerStatus) TableName() string { return "farm_miner_statuses" }

// ===== 矿机配置变更事件 =====

type MinerEvent struct {
	ID              int64     `json:"id" xorm:"'id' pk autoincr"`
	MinerResourceID int64     `json:"miner_resource_id" xorm:"'miner_resource_id' notnull index"`
	No              string    `json:"no" xorm:"varchar(100)"`
	IP              string    `json:"ip" xorm:"'ip' varchar(50)"`
	MAC             string    `json:"mac" xorm:"'mac' varchar(50)"`
	Source          string    `json:"source" xorm:"varchar(50)"`
	BeforeConf      string    `json:"before_conf" xorm:"text"`
	AfterConf       string    `json:"after_conf" xorm:"text"`
	Strategy        string    `json:"strategy" xorm:"text"`
	CreatedAt       time.Time `json:"created_at" xorm:"created"`
}

func (MinerEvent) TableName() string { return "farm_miner_events" }

// ===== 固件版本 =====

type MinerBit struct {
	ID        int64     `json:"id" xorm:"'id' pk autoincr"`
	Algo      string    `json:"algo" xorm:"varchar(50) notnull"`
	Code      string    `json:"code" xorm:"varchar(100)"`
	Version   string    `json:"version" xorm:"varchar(50)"`
	Checksum  string    `json:"checksum" xorm:"varchar(200)"`
	URL       string    `json:"url" xorm:"'url' varchar(500)"`
	CreatedAt time.Time `json:"created_at" xorm:"created"`
}

func (MinerBit) TableName() string { return "farm_miner_bits" }

// ===== Rootfs 镜像 =====

type Rootfs struct {
	ID        int64     `json:"id" xorm:"'id' pk autoincr"`
	Code      string    `json:"code" xorm:"varchar(100)"`
	Version   string    `json:"version" xorm:"varchar(50)"`
	Checksum  string    `json:"checksum" xorm:"varchar(200)"`
	URL       string    `json:"url" xorm:"'url' varchar(500)"`
	CreatedAt time.Time `json:"created_at" xorm:"created"`
}

func (Rootfs) TableName() string { return "farm_rootfs" }

// ===== 扫描任务 =====

type ScanTask struct {
	ID        int64     `json:"id" xorm:"'id' pk autoincr"`
	FarmID    int64     `json:"farm_id" xorm:"'farm_id' notnull index"`
	Status    string    `json:"status" xorm:"varchar(20) default 'pending'"`
	CreatedAt time.Time `json:"created_at" xorm:"created"`
	UpdatedAt time.Time `json:"updated_at" xorm:"updated"`
}

func (ScanTask) TableName() string { return "farm_scan_tasks" }

type ScanResult struct {
	ID         int64     `json:"id" xorm:"'id' pk autoincr"`
	ScanTaskID int64     `json:"scan_task_id" xorm:"'scan_task_id' notnull index"`
	IP         string    `json:"ip" xorm:"'ip' varchar(50)"`
	MAC        string    `json:"mac" xorm:"'mac' varchar(50)"`
	Brand      string    `json:"brand" xorm:"varchar(50)"`
	MinerType  string    `json:"miner_type" xorm:"varchar(100)"`
	Hostname   string    `json:"hostname" xorm:"varchar(100)"`
	Status     string    `json:"status" xorm:"varchar(20) default 'unknown'"`
	ErrorCode  int       `json:"error_code" xorm:"default 0"`
	ErrorMsg   string    `json:"error_msg" xorm:"text"`
	Content    string    `json:"content" xorm:"text"`
	CreatedAt  time.Time `json:"created_at" xorm:"created"`
}

func (ScanResult) TableName() string { return "farm_scan_results" }

// ===== 关机记录 =====

type ShutdownRecord struct {
	ID              int64     `json:"id" xorm:"'id' pk autoincr"`
	MinerResourceID int64     `json:"miner_resource_id" xorm:"'miner_resource_id' notnull index"`
	Status          string    `json:"status" xorm:"varchar(20)"`
	Reason          string    `json:"reason" xorm:"varchar(500)"`
	CreatedAt       time.Time `json:"created_at" xorm:"created"`
}

func (ShutdownRecord) TableName() string { return "farm_shutdown_records" }

// ===== Agent 版本管理 =====

type AgentVersion struct {
	ID          int64     `json:"id" xorm:"'id' pk autoincr"`
	Version     string    `json:"version" xorm:"varchar(50) notnull index"`
	Platform    string    `json:"platform" xorm:"varchar(50) notnull"`
	Description string    `json:"description" xorm:"text"`
	SHA256      string    `json:"sha256" xorm:"varchar(128)"`
	FileSize    int64     `json:"file_size"`
	FilePath    string    `json:"-" xorm:"varchar(500)"`
	IsActive    bool      `json:"is_active" xorm:"default true"`
	CreatedAt   time.Time `json:"created_at" xorm:"created"`
	UpdatedAt   time.Time `json:"updated_at" xorm:"updated"`
}

func (AgentVersion) TableName() string { return "farm_agent_versions" }

// ===== Agent 升级任务 =====

type AgentUpgradeTask struct {
	ID            int64     `json:"id" xorm:"'id' pk autoincr"`
	AgentDBID     int64     `json:"agent_db_id" xorm:"'agent_db_id' notnull index"`
	AgentID       string    `json:"agent_id" xorm:"'agent_id' varchar(50) notnull index"`
	TargetVersion string    `json:"target_version" xorm:"varchar(50) notnull"`
	Status        string    `json:"status" xorm:"varchar(20) default 'pending'"`
	ErrorMsg      string    `json:"error_msg" xorm:"text"`
	CreatedAt     time.Time `json:"created_at" xorm:"created"`
	UpdatedAt     time.Time `json:"updated_at" xorm:"updated"`
}

func (AgentUpgradeTask) TableName() string { return "farm_agent_upgrade_tasks" }

type UpgradeTaskStatus string

const (
	UpgradeStatusPending UpgradeTaskStatus = "pending"
	UpgradeStatusSending UpgradeTaskStatus = "sending"
	UpgradeStatusSuccess UpgradeTaskStatus = "success"
	UpgradeStatusFailed  UpgradeTaskStatus = "failed"
)
