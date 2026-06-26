package config

import (
	"fmt"
	"sync"

	"github.com/spf13/viper"
)

type Config struct {
	// API 注册模式（推荐）：只需这两个字段，其余自动获取
	FarmAPIURL string `mapstructure:"farm_api_url"`
	AgentToken string `mapstructure:"agent_token"`

	// 以下字段在 API 模式下由注册接口动态填充，手动模式下需写入配置文件
	AgentID        string         `mapstructure:"agent_id"`
	Miner          MinerConfig    `mapstructure:"miner"`
	FarmCodes      []string       `mapstructure:"farm_codes"`
	MaxConcurrency int            `mapstructure:"max_concurrency"`
	RabbitMQ       RabbitMQConfig `mapstructure:"rabbitmq"`
	Log            LogConfig      `mapstructure:"log"`
	Update         UpdateConfig   `mapstructure:"update"`
	LogShip        LogShipConfig  `mapstructure:"log_ship"`

	// 由 API 注册动态填充，不写入配置文件
	Queues       map[string]QueueMap `mapstructure:"-"`
	ReportQueues ReportQueues        `mapstructure:"-"`
	WSURL        string              `mapstructure:"-"`
}

type MinerConfig struct {
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
	Timeout  int    `mapstructure:"timeout"`
	Scheme   string `mapstructure:"scheme"`
}

type RabbitMQConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
	VHost    string `mapstructure:"vhost"`
}

type QueueMap struct {
	MinerUpgrade string `json:"miner_upgrade"`
	MinerStatus  string `json:"miner_status"`
	ScanMiners   string `json:"scan_miners"`
	MinerControl string `json:"miner_control"`
	MinerNetwork string `json:"miner_network"`
	MinerDebug   string `json:"miner_debug"`
}

type ReportQueues struct {
	AgentResult       string `json:"agent_result"`
	AgentStatusReport string `json:"agent_status_report"`
	AgentScanResult   string `json:"agent_scan_result"`
	AgentHeartbeat    string `json:"agent_heartbeat"`
}

type LogConfig struct {
	Level string `mapstructure:"level"`
	File  string `mapstructure:"file"`
}

type UpdateConfig struct {
	Enabled             bool   `mapstructure:"enabled"`
	ManifestURL         string `mapstructure:"manifest_url"`
	CheckInterval       int    `mapstructure:"check_interval"`
	AutoRestart         bool   `mapstructure:"auto_restart"`
	InsecureSkipVerify  bool   `mapstructure:"insecure_skip_verify"`
	Platform            string `mapstructure:"platform"`
	DownloadTimeoutSecs int    `mapstructure:"download_timeout_secs"`
}

type LogShipConfig struct {
	Enabled        bool `mapstructure:"enabled"`
	FlushInterval  int  `mapstructure:"flush_interval"`
	MaxBatch       int  `mapstructure:"max_batch"`
	MaxBytes       int  `mapstructure:"max_bytes"`
	TimeoutSeconds int  `mapstructure:"timeout_seconds"`
}

// IsAPIMode returns true when the agent should register via Farm API on startup.
func (c *Config) IsAPIMode() bool {
	return c.FarmAPIURL != "" && c.AgentToken != ""
}

var (
	cfg  *Config
	once sync.Once
)

func Load(path string) (*Config, error) {
	var loadErr error
	once.Do(func() {
		viper.SetConfigFile(path)
		viper.SetConfigType("yaml")

		viper.SetDefault("miner.username", "root")
		viper.SetDefault("miner.password", "root")
		viper.SetDefault("miner.timeout", 30)
		viper.SetDefault("miner.scheme", "http")
		viper.SetDefault("max_concurrency", 20)
		viper.SetDefault("rabbitmq.port", 5672)
		viper.SetDefault("rabbitmq.vhost", "/")
		viper.SetDefault("log.level", "info")
		viper.SetDefault("update.enabled", false)
		viper.SetDefault("update.check_interval", 3600)
		viper.SetDefault("update.auto_restart", true)
		viper.SetDefault("update.download_timeout_secs", 60)
		viper.SetDefault("log_ship.enabled", true)
		viper.SetDefault("log_ship.flush_interval", 5)
		viper.SetDefault("log_ship.max_batch", 200)
		viper.SetDefault("log_ship.max_bytes", 256*1024)
		viper.SetDefault("log_ship.timeout_seconds", 10)

		if err := viper.ReadInConfig(); err != nil {
			loadErr = fmt.Errorf("read config: %w", err)
			return
		}

		cfg = &Config{}
		if err := viper.Unmarshal(cfg); err != nil {
			loadErr = fmt.Errorf("unmarshal config: %w", err)
			return
		}

		// API 模式下 agent_id 和 farm_codes 由注册接口返回，无需静态配置
		if !cfg.IsAPIMode() {
			if cfg.AgentID == "" {
				loadErr = fmt.Errorf("agent_id is required (or set farm_api_url + agent_token for API mode)")
				return
			}
			if len(cfg.FarmCodes) == 0 {
				loadErr = fmt.Errorf("farm_codes is required (or set farm_api_url + agent_token for API mode)")
				return
			}
		}
	})
	return cfg, loadErr
}

func Get() *Config {
	return cfg
}
