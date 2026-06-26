package minerapi

// AuthAwareAdapter is an optional extension of MinerAdapter for brands that
// support per-request authentication overrides (e.g., brand credentials from DB).
type AuthAwareAdapter interface {
	GetMinerStatusWithAuth(ip string, auth *RequestAuth) (*UnifiedMinerStatus, error)
	GetSystemInfoWithAuth(ip string, auth *RequestAuth) (*UnifiedSystemInfo, error)
	GetMinerConfWithAuth(ip string, auth *RequestAuth) (*UnifiedMinerConf, error)
	GetNetworkInfoWithAuth(ip string, auth *RequestAuth) (*UnifiedNetworkInfo, error)
}

// MinerAdapter defines the interface that each miner brand must implement.
// Different brands (VolcMiner, Antminer, Whatsminer, etc.) implement this
// interface with their specific API protocols.
type MinerAdapter interface {
	BrandCode() string

	// Detect probes the given IP to determine if this adapter can communicate
	// with the miner at that address. Used for auto-detection during scanning.
	Detect(ip string) bool

	// SupportedActions returns the list of control actions this adapter supports.
	SupportedActions() []string

	// Information retrieval
	GetSystemInfo(ip string) (*UnifiedSystemInfo, error)
	GetMinerStatus(ip string) (*UnifiedMinerStatus, error)
	GetMinerConf(ip string) (*UnifiedMinerConf, error)
	GetNetworkInfo(ip string) (*UnifiedNetworkInfo, error)

	// Configuration
	SetMinerConf(ip string, conf map[string]string) error
	SetMinerConfJSON(ip string, conf interface{}) error
	SetNetworkConf(ip string, conf map[string]string) error

	// Control
	Reboot(ip string) error
	KillMiner(ip string) error
	ResetConf(ip string) error
	ChangePassword(ip, curPwd, newPwd string) error

	// Extended operations (return ErrNotSupported if not available)
	SetLED(ip, ledType string) (string, error)
	SyncTime(ip string) (string, error)
	ClearRefine(ip string) error
	SetSilentReboot(ip, mode string) error
	SetNoNetworkRun(ip, mode string) error
	NetworkDiag(ip, diagType, addr string) (string, error)
	GetMonitor(ip string) (string, error)
	GetKernelLog(ip, filename string) (string, error)
	GetLogFileList(ip string) (string, error)
	CreateBackup(ip string) (string, error)
	UpgradeFirmware(ip, filePath string) error
	UploadConf(ip, filePath string) error
}
