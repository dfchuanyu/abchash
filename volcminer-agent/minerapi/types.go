package minerapi

import "encoding/json"

// BaseResponse is the common JSON wrapper for most VolcMiner CGI responses.
type BaseResponse struct {
	Code string      `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data,omitempty"`
}

// ========== get_miner_statusV1 ==========

type MinerStatusResponse struct {
	Code string          `json:"code"`
	Msg  string          `json:"msg"`
	Data json.RawMessage `json:"data"`
}

type MinerStatusData struct {
	Elapsed     string    `json:"elapsed"`
	Ghs5s       string    `json:"ghs5s"`
	Ghsav       string    `json:"ghsav"`
	AmbientTemp string    `json:"ambient_temp"`
	Power       string    `json:"power"`
	Voltage     string    `json:"voltage"`
	Current     string    `json:"current"`
	Localwork   string    `json:"localwork"`
	Utility     string    `json:"utility"`
	WU          string    `json:"wu"`
	Bestshare   string    `json:"bestshare"`
	RunningMode string    `json:"running_mode"`
	Pools       PoolsInfo `json:"pools"`
	Chains      []Chain   `json:"chains"`
	Fan         FanInfo   `json:"fan"`
}

type PoolsInfo struct {
	Total    PoolTotal    `json:"total"`
	HW       PoolHW       `json:"hw"`
	PoolDtls []PoolDetail `json:"pool_dtls"`
}

type PoolTotal struct {
	TGetworks  string `json:"t_getworks"`
	TAccepted  string `json:"t_accepted"`
	TNonce     string `json:"t_nonce"`
	TDiffa     string `json:"t_diffa"`
	TDiffr     string `json:"t_diffr"`
	TDiffs     string `json:"t_diffs"`
	TRejected  string `json:"t_rejected"`
	TDiscarded string `json:"t_discarded"`
	TStale     string `json:"t_stale"`
}

type PoolHW struct {
	HHw        string `json:"h_hw"`
	HDiff1Ratio string `json:"h_diff1_ratio"`
	HDiffaRatio string `json:"h_diffa_ratio"`
}

type PoolDetail struct {
	Index     string `json:"index"`
	URL       string `json:"url"`
	User      string `json:"user"`
	Status    string `json:"status"`
	Diff      string `json:"diff"`
	Getworks  string `json:"getworks"`
	Priority  string `json:"priority"`
	Accepted  string `json:"accepted"`
	Nonce     string `json:"nonce"`
	Diffa     string `json:"diffa"`
	Diffr     string `json:"diffr"`
	Diffs     string `json:"diffs"`
	Rejected  string `json:"rejected"`
	Discarded string `json:"discarded"`
	Stale     string `json:"stale"`
	Lsdiff    string `json:"lsdiff"`
	Lstime    string `json:"lstime"`
}

type Chain struct {
	Index    string `json:"index"`
	ChainAcn string `json:"chain_acn"`
	Temp     string `json:"temp"`
	HW       string `json:"hw"`
	ChainRate string `json:"chain_rate"`
	ChainAcs string `json:"chain_acs"`
	Freq     string `json:"freq"`
}

type FanInfo struct {
	Fan1 string `json:"fan1"`
	Fan2 string `json:"fan2"`
	Fan3 string `json:"fan3"`
	Fan4 string `json:"fan4"`
}

// ========== get_network_infoV1 ==========

type NetworkInfoResponse struct {
	Code string          `json:"code"`
	Msg  string          `json:"msg"`
	Data NetworkInfoData `json:"data"`
}

type NetworkInfoData struct {
	BBNettype        string `json:"bb_nettype"`
	BBNetdevice      string `json:"bb_netdevice"`
	BBMacaddr        string `json:"bb_macaddr"`
	BBIpaddress      string `json:"bb_ipaddress"`
	BBNetmask        string `json:"bb_netmask"`
	BBConfHostname   string `json:"bb_conf_hostname"`
	BBConfNettype    string `json:"bb_conf_nettype"`
	BBConfIpaddress  string `json:"bb_conf_ipaddress"`
	BBConfNetmask    string `json:"bb_conf_netmask"`
	BBConfGateway    string `json:"bb_conf_gateway"`
	BBConfDnsservers string `json:"bb_conf_dnsservers"`
}

// ========== get_miner_confV1 ==========

type MinerConfResponse struct {
	Code string        `json:"code"`
	Msg  string        `json:"msg"`
	Data MinerConfData `json:"data"`
}

type MinerConfData struct {
	Cfgs     []MinerCfgEntry `json:"cfgs"`
	Keepower string          `json:"keepower"`
	Debug    DebugConfig     `json:"debug"`
	Runmode  string          `json:"runmode"`
	Voltage  string          `json:"voltage"`
}

type MinerCfgEntry struct {
	Pools       []PoolConfig `json:"pools"`
	APIListen   bool         `json:"api-listen"`
	APINetwork  bool         `json:"api-network"`
	APIGroups   string       `json:"api-groups"`
	APIAllow    string       `json:"api-allow"`
	FanCtrl     string       `json:"fan-ctrl,omitempty"`
	FanPwmFront string       `json:"fan-pwm-front,omitempty"`
	FanPwmBack  string       `json:"fan-pwm-back,omitempty"`
	UseVil      bool         `json:"use-vil"`
	Freq        string       `json:"freq"`
	SramVoltage string       `json:"sram-voltage"`
	CoinType    string       `json:"coin-type"`
}

type PoolConfig struct {
	URL  string `json:"url"`
	User string `json:"user"`
	Pass string `json:"pass"`
}

type DebugConfig struct {
	BBDebugEnable     bool   `json:"bb_debug_enable"`
	TM                string `json:"tm"`
	BBPllSwitchTime   int    `json:"bb_pll_switch_time"`
	BBPllSwitchStep   int    `json:"bb_pll_switch_step"`
	BBStartupVoltage  int    `json:"bb_startup_voltage"`
	BBTargetVoltage   int    `json:"bb_target_voltage"`
	BBChain0ActiveNum int    `json:"bb_chain0_active_chipnum"`
	BBChain1ActiveNum int    `json:"bb_chain1_active_chipnum"`
	BBChain2ActiveNum int    `json:"bb_chain2_active_chipnum"`
	BBChain3ActiveNum int    `json:"bb_chain3_active_chipnum"`
	BBChain4ActiveNum int    `json:"bb_chain4_active_chipnum"`
	BBChain5ActiveNum int    `json:"bb_chain5_active_chipnum"`
	BBChain6ActiveNum int    `json:"bb_chain6_active_chipnum"`
	BBChain7ActiveNum int    `json:"bb_chain7_active_chipnum"`
	BBChain0Freq      int    `json:"bb_chain0_freq"`
	BBChain1Freq      int    `json:"bb_chain1_freq"`
	BBChain2Freq      int    `json:"bb_chain2_freq"`
	BBChain3Freq      int    `json:"bb_chain3_freq"`
	BBChain4Freq      int    `json:"bb_chain4_freq"`
	BBChain5Freq      int    `json:"bb_chain5_freq"`
	BBChain6Freq      int    `json:"bb_chain6_freq"`
	BBChain7Freq      int    `json:"bb_chain7_freq"`
}

// ========== get_system_infoV1 ==========

type SystemInfoResponse struct {
	Code string          `json:"code"`
	Msg  string          `json:"msg"`
	Data json.RawMessage `json:"data"`
}

type SystemInfoData struct {
	MinerType               string `json:"minertype"`
	Nettype                 string `json:"nettype"`
	Netdevice               string `json:"netdevice"`
	Macaddr                 string `json:"macaddr"`
	Hostname                string `json:"hostname"`
	Ipaddress               string `json:"ipaddress"`
	Netmask                 string `json:"netmask"`
	Gateway                 string `json:"gateway"`
	Dnsservers              string `json:"dnsservers"`
	Curtime                 string `json:"curtime"`
	Uptime                  string `json:"uptime"`
	Loadaverage             string `json:"loadaverage"`
	MemTotal                string `json:"mem_total"`
	MemUsed                 string `json:"mem_used"`
	MemFree                 string `json:"mem_free"`
	MemBuffers              string `json:"mem_buffers"`
	MemCached               string `json:"mem_cached"`
	SystemMode              string `json:"system_mode"`
	BBHwv                   string `json:"bb_hwv"`
	SystemKernelVersion     string `json:"system_kernel_version"`
	SystemFilesystemVersion string `json:"system_filesystem_version"`
	CgminerVersion          string `json:"cgminer_version"`
	MachineTime             string `json:"machine_time"`
}

// ========== set_miner_conf ==========

type SetMinerConfRequest struct {
	Pool1URL               string `json:"_bb_pool1url"`
	Pool1User              string `json:"_bb_pool1user"`
	Pool1Pw                string `json:"_bb_pool1pw"`
	Pool2URL               string `json:"_bb_pool2url"`
	Pool2User              string `json:"_bb_pool2user"`
	Pool2Pw                string `json:"_bb_pool2pw"`
	Pool3URL               string `json:"_bb_pool3url"`
	Pool3User              string `json:"_bb_pool3user"`
	Pool3Pw                string `json:"_bb_pool3pw"`
	Nobeeper               string `json:"_bb_nobeeper"`
	Notempoverctrl         string `json:"_bb_notempoverctrl"`
	FanCustomizeSwitch     string `json:"_bb_fan_customize_switch"`
	FanCustomizeValueFront string `json:"_bb_fan_customize_value_front"`
	FanCustomizeValueBack  string `json:"_bb_fan_customize_value_back"`
	Freq                   string `json:"_bb_freq"`
	CoinType               string `json:"_bb_coin_type"`
	Runmode                string `json:"_bb_runmode"`
	VoltageCustomizeValue  string `json:"_bb_voltage_customize_value"`
	Ema                    string `json:"_bb_ema"`
	Debug                  string `json:"_bb_debug"`
}

// ========== set_network_conf ==========

type SetNetworkConfRequest struct {
	ConfNettype    string `json:"_bb_conf_nettype"`
	ConfHostname   string `json:"_bb_conf_hostname"`
	ConfIpaddress  string `json:"_bb_conf_ipaddress,omitempty"`
	ConfNetmask    string `json:"_bb_conf_netmask,omitempty"`
	ConfGateway    string `json:"_bb_conf_gateway,omitempty"`
	ConfDnsservers string `json:"_bb_conf_dnsservers,omitempty"`
}

// ========== passwdV1 ==========

type ChangePasswordRequest struct {
	CurPwd string `json:"cur_pwd"`
	NewPwd string `json:"new_pwd"`
}

// ========== sync_timeV1 ==========

type SyncTimeResponse struct {
	Code string `json:"code"`
	Msg  string `json:"msg"`
	Data string `json:"data"`
}

// ========== create_conf_backupV1 ==========

type BackupResponse struct {
	Code string `json:"code"`
	Msg  string `json:"msg"`
	Data string `json:"data"`
}

// ========== get_silent_reboot (GET) ==========

type SilentRebootResponse struct {
	Code string `json:"code"`
	Msg  string `json:"msg"`
	Data string `json:"data"`
}
