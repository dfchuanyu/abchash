package volcminer

import (
	"volcminer-agent/minerapi"
)

const BrandCodeVolcMiner = "volcminer"

type Adapter struct{}

func New() *Adapter {
	return &Adapter{}
}

func (a *Adapter) BrandCode() string {
	return BrandCodeVolcMiner
}

func (a *Adapter) Detect(ip string) bool {
	info, err := minerapi.GetSystemInfo(ip)
	if err != nil {
		return false
	}
	return info != nil && info.MinerType != ""
}

func (a *Adapter) SupportedActions() []string {
	return []string{
		"reboot", "reset", "kill_cgminer", "clear_refine", "led",
		"change_password", "upgrade", "backup", "monitor",
		"network_diag", "sync_time", "set_silent_reboot", "set_no_network",
		"kernel_log", "log_file_list", "upload_conf",
	}
}

// ===== Information Retrieval =====

func (a *Adapter) GetSystemInfo(ip string) (*minerapi.UnifiedSystemInfo, error) {
	info, err := minerapi.GetSystemInfo(ip)
	if err != nil {
		return nil, err
	}
	return &minerapi.UnifiedSystemInfo{
		MinerType:       info.MinerType,
		Brand:           BrandCodeVolcMiner,
		MAC:             info.Macaddr,
		Hostname:        info.Hostname,
		IPAddress:       info.Ipaddress,
		FirmwareVersion: info.SystemFilesystemVersion,
		KernelVersion:   info.SystemKernelVersion,
		CgminerVersion:  info.CgminerVersion,
	}, nil
}

func (a *Adapter) GetMinerStatus(ip string) (*minerapi.UnifiedMinerStatus, error) {
	status, err := minerapi.GetMinerStatus(ip)
	if err != nil {
		return nil, err
	}

	chains := make([]minerapi.UnifiedChain, len(status.Chains))
	for i, c := range status.Chains {
		chains[i] = minerapi.UnifiedChain{
			Index:     c.Index,
			ChainAcn:  c.ChainAcn,
			Temp:      c.Temp,
			HW:        c.HW,
			ChainRate: c.ChainRate,
			ChainAcs:  c.ChainAcs,
			Freq:      c.Freq,
		}
	}

	var totalAccepted, totalRejected string
	if status.Pools.Total.TAccepted != "" {
		totalAccepted = status.Pools.Total.TAccepted
	}
	if status.Pools.Total.TRejected != "" {
		totalRejected = status.Pools.Total.TRejected
	}

	poolDetails := make([]minerapi.UnifiedPoolDetail, len(status.Pools.PoolDtls))
	for i, p := range status.Pools.PoolDtls {
		poolDetails[i] = minerapi.UnifiedPoolDetail{
			Index:    p.Index,
			URL:      p.URL,
			User:     p.User,
			Status:   p.Status,
			Accepted: p.Accepted,
			Rejected: p.Rejected,
		}
	}

	return &minerapi.UnifiedMinerStatus{
		GHs5s:       status.Ghs5s,
		GHsAv:       status.Ghsav,
		Elapsed:     status.Elapsed,
		Power:       status.Power,
		Voltage:     status.Voltage,
		Current:     status.Current,
		RunningMode: status.RunningMode,
		Chains:      chains,
		Fans: minerapi.UnifiedFans{
			Fan1: status.Fan.Fan1,
			Fan2: status.Fan.Fan2,
			Fan3: status.Fan.Fan3,
			Fan4: status.Fan.Fan4,
		},
		Pools: minerapi.UnifiedPools{
			TotalAccepted: totalAccepted,
			TotalRejected: totalRejected,
			TotalHW:       status.Pools.HW.HHw,
			PoolDetails:   poolDetails,
		},
	}, nil
}

func (a *Adapter) GetMinerConf(ip string) (*minerapi.UnifiedMinerConf, error) {
	conf, err := minerapi.GetMinerConf(ip)
	if err != nil {
		return nil, err
	}

	result := &minerapi.UnifiedMinerConf{}
	if len(conf.Cfgs) > 0 {
		result.CoinType = conf.Cfgs[0].CoinType
		result.Freq = conf.Cfgs[0].Freq
		for _, p := range conf.Cfgs[0].Pools {
			result.Pools = append(result.Pools, minerapi.UnifiedPoolConfig{
				URL:  p.URL,
				User: p.User,
				Pass: p.Pass,
			})
		}
	}
	return result, nil
}

func (a *Adapter) GetNetworkInfo(ip string) (*minerapi.UnifiedNetworkInfo, error) {
	info, err := minerapi.GetNetworkInfo(ip)
	if err != nil {
		return nil, err
	}
	return &minerapi.UnifiedNetworkInfo{
		NetType:    info.BBNettype,
		MacAddr:    info.BBMacaddr,
		IPAddress:  info.BBIpaddress,
		Netmask:    info.BBNetmask,
		Gateway:    info.BBConfGateway,
		DNSServers: info.BBConfDnsservers,
		Hostname:   info.BBConfHostname,
	}, nil
}

// ===== Auth-aware variants =====

func (a *Adapter) GetMinerStatusWithAuth(ip string, auth *minerapi.RequestAuth) (*minerapi.UnifiedMinerStatus, error) {
	status, err := minerapi.GetMinerStatusWithAuth(ip, auth)
	if err != nil {
		return nil, err
	}

	chains := make([]minerapi.UnifiedChain, len(status.Chains))
	for i, c := range status.Chains {
		chains[i] = minerapi.UnifiedChain{
			Index:     c.Index,
			ChainAcn:  c.ChainAcn,
			Temp:      c.Temp,
			HW:        c.HW,
			ChainRate: c.ChainRate,
			ChainAcs:  c.ChainAcs,
			Freq:      c.Freq,
		}
	}

	var totalAccepted, totalRejected string
	if status.Pools.Total.TAccepted != "" {
		totalAccepted = status.Pools.Total.TAccepted
	}
	if status.Pools.Total.TRejected != "" {
		totalRejected = status.Pools.Total.TRejected
	}

	poolDetails := make([]minerapi.UnifiedPoolDetail, len(status.Pools.PoolDtls))
	for i, p := range status.Pools.PoolDtls {
		poolDetails[i] = minerapi.UnifiedPoolDetail{
			Index:    p.Index,
			URL:      p.URL,
			User:     p.User,
			Status:   p.Status,
			Accepted: p.Accepted,
			Rejected: p.Rejected,
		}
	}

	return &minerapi.UnifiedMinerStatus{
		GHs5s:       status.Ghs5s,
		GHsAv:       status.Ghsav,
		Elapsed:     status.Elapsed,
		Power:       status.Power,
		Voltage:     status.Voltage,
		Current:     status.Current,
		RunningMode: status.RunningMode,
		Chains:      chains,
		Fans: minerapi.UnifiedFans{
			Fan1: status.Fan.Fan1,
			Fan2: status.Fan.Fan2,
			Fan3: status.Fan.Fan3,
			Fan4: status.Fan.Fan4,
		},
		Pools: minerapi.UnifiedPools{
			TotalAccepted: totalAccepted,
			TotalRejected: totalRejected,
			TotalHW:       status.Pools.HW.HHw,
			PoolDetails:   poolDetails,
		},
	}, nil
}

func (a *Adapter) GetSystemInfoWithAuth(ip string, auth *minerapi.RequestAuth) (*minerapi.UnifiedSystemInfo, error) {
	info, err := minerapi.GetSystemInfoWithAuth(ip, auth)
	if err != nil {
		return nil, err
	}
	return &minerapi.UnifiedSystemInfo{
		MinerType:       info.MinerType,
		Brand:           BrandCodeVolcMiner,
		MAC:             info.Macaddr,
		Hostname:        info.Hostname,
		IPAddress:       info.Ipaddress,
		FirmwareVersion: info.SystemFilesystemVersion,
		KernelVersion:   info.SystemKernelVersion,
		CgminerVersion:  info.CgminerVersion,
	}, nil
}

func (a *Adapter) GetMinerConfWithAuth(ip string, auth *minerapi.RequestAuth) (*minerapi.UnifiedMinerConf, error) {
	conf, err := minerapi.GetMinerConfWithAuth(ip, auth)
	if err != nil {
		return nil, err
	}
	result := &minerapi.UnifiedMinerConf{}
	if len(conf.Cfgs) > 0 {
		result.CoinType = conf.Cfgs[0].CoinType
		result.Freq = conf.Cfgs[0].Freq
		for _, p := range conf.Cfgs[0].Pools {
			result.Pools = append(result.Pools, minerapi.UnifiedPoolConfig{
				URL:  p.URL,
				User: p.User,
				Pass: p.Pass,
			})
		}
	}
	return result, nil
}

func (a *Adapter) GetNetworkInfoWithAuth(ip string, auth *minerapi.RequestAuth) (*minerapi.UnifiedNetworkInfo, error) {
	info, err := minerapi.GetNetworkInfoWithAuth(ip, auth)
	if err != nil {
		return nil, err
	}
	return &minerapi.UnifiedNetworkInfo{
		NetType:    info.BBNettype,
		MacAddr:    info.BBMacaddr,
		IPAddress:  info.BBIpaddress,
		Netmask:    info.BBNetmask,
		Gateway:    info.BBConfGateway,
		DNSServers: info.BBConfDnsservers,
		Hostname:   info.BBConfHostname,
	}, nil
}

// ===== Configuration =====

func (a *Adapter) SetMinerConf(ip string, conf map[string]string) error {
	return minerapi.SetMinerConf(ip, conf)
}

func (a *Adapter) SetMinerConfJSON(ip string, conf interface{}) error {
	return minerapi.SetMinerConfJSON(ip, conf)
}

func (a *Adapter) SetNetworkConf(ip string, conf map[string]string) error {
	req := minerapi.SetNetworkConfRequest{
		ConfNettype:    conf["conf_nettype"],
		ConfHostname:   conf["conf_hostname"],
		ConfIpaddress:  conf["conf_ipaddress"],
		ConfNetmask:    conf["conf_netmask"],
		ConfGateway:    conf["conf_gateway"],
		ConfDnsservers: conf["conf_dnsservers"],
	}
	return minerapi.SetNetworkConf(ip, req)
}

// ===== Control =====

func (a *Adapter) Reboot(ip string) error {
	return minerapi.Reboot(ip)
}

func (a *Adapter) KillMiner(ip string) error {
	return minerapi.KillCgminer(ip)
}

func (a *Adapter) ResetConf(ip string) error {
	return minerapi.ResetConf(ip)
}

func (a *Adapter) ChangePassword(ip, curPwd, newPwd string) error {
	return minerapi.ChangePassword(ip, curPwd, newPwd)
}

// ===== Extended Operations =====

func (a *Adapter) SetLED(ip, ledType string) (string, error) {
	return minerapi.SetLED(ip, ledType)
}

func (a *Adapter) SyncTime(ip string) (string, error) {
	return minerapi.SyncTime(ip)
}

func (a *Adapter) ClearRefine(ip string) error {
	return minerapi.ClearRefine(ip)
}

func (a *Adapter) SetSilentReboot(ip, mode string) error {
	return minerapi.SetSilentReboot(ip, mode)
}

func (a *Adapter) SetNoNetworkRun(ip, mode string) error {
	return minerapi.SetNoNetworkRun(ip, mode)
}

func (a *Adapter) NetworkDiag(ip, diagType, addr string) (string, error) {
	return minerapi.NetworkDiag(ip, diagType, addr)
}

func (a *Adapter) GetMonitor(ip string) (string, error) {
	return minerapi.GetMonitor(ip)
}

func (a *Adapter) GetKernelLog(ip, filename string) (string, error) {
	return minerapi.GetKernelLog(ip, filename)
}

func (a *Adapter) GetLogFileList(ip string) (string, error) {
	return minerapi.GetLogFileList(ip)
}

func (a *Adapter) CreateBackup(ip string) (string, error) {
	return minerapi.CreateBackup(ip)
}

func (a *Adapter) UpgradeFirmware(ip, filePath string) error {
	return minerapi.UpgradeFirmware(ip, filePath)
}

func (a *Adapter) UploadConf(ip, filePath string) error {
	return minerapi.UploadConf(ip, filePath)
}

// RegisterAdapter registers the VolcMiner adapter in the global registry.
// Call this after config/logger initialization.
func RegisterAdapter() {
	minerapi.Register(New())
}
