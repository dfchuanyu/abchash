package jobs

import (
	"encoding/json"
	"fmt"

	"volcminer-agent/config"
	"volcminer-agent/minerapi"
	"volcminer-agent/reporter"
	"volcminer-agent/utils"

	"go.uber.org/zap"
)

type StatusJobMessage struct {
	IPs         []IPRange `json:"ips"`
	FarmCode    string    `json:"farm_code"`
	IncludeConf bool      `json:"include_conf"`
}

type IPRange struct {
	IPR       string `json:"ipr"`
	BeginIP   string `json:"begin_ip"`
	EndIP     string `json:"end_ip"`
	MinerCode string `json:"miner_code"`
	Brand     string `json:"brand"`
	Username  string `json:"username,omitempty"`
	Password  string `json:"password,omitempty"`
	AuthType  string `json:"auth_type,omitempty"`
	Port      int    `json:"port,omitempty"`
	Scheme    string `json:"scheme,omitempty"`
}

func handleStatusJob(body []byte) error {
	var msg StatusJobMessage
	if err := json.Unmarshal(body, &msg); err != nil {
		return fmt.Errorf("unmarshal status job: %w", err)
	}

	config.Logger.Info("status job received",
		zap.String("farm_code", msg.FarmCode),
		zap.Int("ip_ranges", len(msg.IPs)),
		zap.Bool("include_conf", msg.IncludeConf),
	)

	type ipEntry struct {
		IP    string
		Brand string
		Auth  *minerapi.RequestAuth
	}

	var allIPs []ipEntry
	for _, ipr := range msg.IPs {
		var ips []string
		if ipr.BeginIP != "" && ipr.EndIP != "" {
			ips = utils.ExpandIPRange(ipr.BeginIP, ipr.EndIP)
		} else if ipr.IPR != "" {
			ips = utils.ParseIPList(ipr.IPR)
		}
		var auth *minerapi.RequestAuth
		if ipr.Username != "" || ipr.Password != "" {
			auth = &minerapi.RequestAuth{
				Username: ipr.Username,
				Password: ipr.Password,
				Port:     ipr.Port,
				Scheme:   ipr.Scheme,
			}
		}
		for _, ip := range ips {
			allIPs = append(allIPs, ipEntry{IP: ip, Brand: ipr.Brand, Auth: auth})
		}
	}

	if len(allIPs) == 0 {
		config.Logger.Warn("no IPs to scan for status")
		return nil
	}

	cfg := config.Get()
	plainIPs := make([]string, len(allIPs))
	entryMap := make(map[string]ipEntry)
	for i, item := range allIPs {
		plainIPs[i] = item.IP
		entryMap[item.IP] = item
	}

	config.Logger.Info("status job polling IPs",
		zap.String("farm_code", msg.FarmCode),
		zap.Int("total", len(plainIPs)),
		zap.Strings("ips", plainIPs),
	)

	results := utils.ConcurrentExecute(plainIPs, cfg.MaxConcurrency, func(ip string) utils.Result {
		entry := entryMap[ip]
		report, err := CollectMinerStatus(ip, msg.FarmCode, entry.Brand, entry.Auth, msg.IncludeConf)
		return utils.Result{IP: ip, Data: report, Err: err}
	})

	var reports []reporter.MinerStatusReport
	var failCount int
	for _, r := range results {
		if r.Err != nil {
			config.Logger.Warn("status collect failed",
				zap.String("ip", r.IP),
				zap.Error(r.Err),
			)
			failCount++
			continue
		}
		if r.Data != nil {
			rep := *r.Data.(*reporter.MinerStatusReport)
			config.Logger.Info("status collect ok",
				zap.String("ip", r.IP),
				zap.String("miner_type", rep.MinerType),
				zap.String("ghs5s", rep.GHs5s),
				zap.String("ghsav", rep.GHsAv),
				zap.String("running_mode", rep.RunningMode),
			)
			reports = append(reports, rep)
		}
	}

	config.Logger.Info("status job summary",
		zap.String("farm_code", msg.FarmCode),
		zap.Int("total", len(plainIPs)),
		zap.Int("success", len(reports)),
		zap.Int("failed", failCount),
	)

	if len(reports) > 0 {
		if err := reporter.ReportMinerStatuses(reports); err != nil {
			config.Logger.Error("report statuses failed", zap.Error(err))
			return err
		}
		config.Logger.Info("status reports sent", zap.Int("count", len(reports)))
	}

	return nil
}

func resolveAdapter(brand string) minerapi.MinerAdapter {
	if brand != "" {
		if a, ok := minerapi.GetAdapter(brand); ok {
			return a
		}
	}
	return minerapi.DefaultAdapter()
}

// CollectMinerStatus gathers status info and builds a report payload.
func CollectMinerStatus(ip, farmCode, brand string, auth *minerapi.RequestAuth, includeConf bool) (*reporter.MinerStatusReport, error) {
	adapter := resolveAdapter(brand)
	if adapter == nil {
		return nil, fmt.Errorf("no adapter available for brand %q", brand)
	}

	var status *minerapi.UnifiedMinerStatus
	var sysInfo *minerapi.UnifiedSystemInfo
	var conf *minerapi.UnifiedMinerConf
	var netInfo *minerapi.UnifiedNetworkInfo

	if auth != nil {
		if aa, ok := adapter.(minerapi.AuthAwareAdapter); ok {
			var err error
			status, err = aa.GetMinerStatusWithAuth(ip, auth)
			if err != nil {
				return nil, err
			}
			var sysErr, confErr, netErr error
			sysInfo, sysErr = aa.GetSystemInfoWithAuth(ip, auth)
			conf, confErr = aa.GetMinerConfWithAuth(ip, auth)
			netInfo, netErr = aa.GetNetworkInfoWithAuth(ip, auth)
			if sysErr != nil {
				config.Logger.Warn("GetSystemInfoWithAuth failed", zap.String("ip", ip), zap.Error(sysErr))
			}
			if confErr != nil {
				config.Logger.Warn("GetMinerConfWithAuth failed", zap.String("ip", ip), zap.Error(confErr))
			}
			if netErr != nil {
				config.Logger.Warn("GetNetworkInfoWithAuth failed", zap.String("ip", ip), zap.Error(netErr))
			}
		} else {
			var err error
			status, err = adapter.GetMinerStatus(ip)
			if err != nil {
				return nil, err
			}
			sysInfo, _ = adapter.GetSystemInfo(ip)
			conf, _ = adapter.GetMinerConf(ip)
			netInfo, _ = adapter.GetNetworkInfo(ip)
		}
	} else {
		var err error
		status, err = adapter.GetMinerStatus(ip)
		if err != nil {
			return nil, err
		}
		sysInfo, _ = adapter.GetSystemInfo(ip)
		conf, _ = adapter.GetMinerConf(ip)
		netInfo, _ = adapter.GetNetworkInfo(ip)
	}

	report := &reporter.MinerStatusReport{
		FarmCode:    farmCode,
		IP:          ip,
		Brand:       adapter.BrandCode(),
		GHs5s:       status.GHs5s,
		GHsAv:       status.GHsAv,
		Elapsed:     status.Elapsed,
		Power:       status.Power,
		Voltage:     status.Voltage,
		Current:     status.Current,
		RunningMode: status.RunningMode,
	}

	chainJSON, _ := json.Marshal(status.Chains)
	report.ChainInfo = string(chainJSON)

	fanJSON, _ := json.Marshal(status.Fans)
	report.FanInfo = string(fanJSON)

	poolJSON, _ := json.Marshal(status.Pools)
	report.PoolInfo = string(poolJSON)

	report.Accepted = status.Pools.TotalAccepted
	report.Rejected = status.Pools.TotalRejected
	report.HW = status.Pools.TotalHW

	if sysInfo != nil {
		report.MAC = sysInfo.MAC
		report.MinerType = sysInfo.MinerType
		report.Hostname = sysInfo.Hostname
		report.FirmwareVersion = sysInfo.FirmwareVersion
	}

	if conf != nil {
		report.CoinType = conf.CoinType
		report.Freq = conf.Freq
		if includeConf {
			if b, err := json.Marshal(conf); err == nil {
				report.MinerConf = string(b)
			}
		}
	}

	if netInfo != nil {
		netJSON, _ := json.Marshal(netInfo)
		report.NetworkConf = string(netJSON)
	}

	return report, nil
}
