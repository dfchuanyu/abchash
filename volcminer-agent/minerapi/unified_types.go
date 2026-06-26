package minerapi

// Unified data structures that are brand-agnostic.
// Each MinerAdapter converts its brand-specific responses into these types.

type UnifiedSystemInfo struct {
	MinerType       string
	Brand           string
	MAC             string
	Hostname        string
	IPAddress       string
	FirmwareVersion string
	KernelVersion   string
	CgminerVersion  string
}

type UnifiedMinerStatus struct {
	GHs5s       string
	GHsAv       string
	Elapsed     string
	Power       string
	Voltage     string
	Current     string
	RunningMode string
	Chains      []UnifiedChain
	Fans        UnifiedFans
	Pools       UnifiedPools
}

type UnifiedChain struct {
	Index     string `json:"index"`
	ChainAcn  string `json:"chain_acn"`
	Temp      string `json:"temp"`
	HW        string `json:"hw"`
	ChainRate string `json:"chain_rate"`
	ChainAcs  string `json:"chain_acs"`
	Freq      string `json:"freq"`
}

type UnifiedFans struct {
	Fan1 string `json:"fan1"`
	Fan2 string `json:"fan2"`
	Fan3 string `json:"fan3"`
	Fan4 string `json:"fan4"`
}

type UnifiedPools struct {
	TotalAccepted string             `json:"total_accepted"`
	TotalRejected string             `json:"total_rejected"`
	TotalHW       string             `json:"total_hw"`
	PoolDetails   []UnifiedPoolDetail `json:"pool_details"`
}

type UnifiedPoolDetail struct {
	Index    string `json:"index"`
	URL      string `json:"url"`
	User     string `json:"user"`
	Status   string `json:"status"`
	Accepted string `json:"accepted"`
	Rejected string `json:"rejected"`
}

type UnifiedMinerConf struct {
	CoinType string
	Freq     string
	Pools    []UnifiedPoolConfig
}

type UnifiedPoolConfig struct {
	URL  string
	User string
	Pass string
}

type UnifiedNetworkInfo struct {
	NetType    string `json:"net_type"`
	MacAddr    string `json:"mac_addr"`
	IPAddress  string `json:"ip_address"`
	Netmask    string `json:"netmask"`
	Gateway    string `json:"gateway"`
	DNSServers string `json:"dns_servers"`
	Hostname   string `json:"hostname"`
}
