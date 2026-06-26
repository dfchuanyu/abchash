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

type ScanJobMessage struct {
	IPs        []string `json:"ips"`
	FarmCode   string   `json:"farm_code"`
	ScanTaskID int64    `json:"scan_task_id"`
	BeginIP    string   `json:"begin_ip"`
	EndIP      string   `json:"end_ip"`
	Brand      string   `json:"brand"`
	Username   string   `json:"username,omitempty"`
	Password   string   `json:"password,omitempty"`
	AuthType   string   `json:"auth_type,omitempty"`
	Port       int      `json:"port,omitempty"`
}

func handleScanJob(body []byte) error {
	var msg ScanJobMessage
	if err := json.Unmarshal(body, &msg); err != nil {
		return fmt.Errorf("unmarshal scan job: %w", err)
	}

	config.Logger.Info("scan job received",
		zap.String("farm_code", msg.FarmCode),
		zap.Int64("scan_task_id", msg.ScanTaskID),
		zap.String("brand", msg.Brand),
	)

	var allIPs []string
	if msg.BeginIP != "" && msg.EndIP != "" {
		allIPs = utils.ExpandIPRange(msg.BeginIP, msg.EndIP)
	}
	for _, ip := range msg.IPs {
		allIPs = append(allIPs, utils.ParseIPList(ip)...)
	}

	if len(allIPs) == 0 {
		config.Logger.Warn("no IPs to scan")
		return nil
	}

	var auth *minerapi.RequestAuth
	if msg.Username != "" || msg.Password != "" {
		auth = &minerapi.RequestAuth{
			Username: msg.Username,
			Password: msg.Password,
			Port:     msg.Port,
		}
	}

	cfg := config.Get()
	results := utils.ConcurrentExecute(allIPs, cfg.MaxConcurrency, func(ip string) utils.Result {
		sysInfo, brand, err := scanMinerIP(ip, msg.Brand, auth)
		if err != nil {
			return utils.Result{IP: ip, Err: err}
		}
		return utils.Result{IP: ip, Data: &scanData{Info: sysInfo, Brand: brand}}
	})

	var reports []reporter.ScanResultReport
	for _, r := range results {
		report := reporter.ScanResultReport{
			FarmCode:   msg.FarmCode,
			ScanTaskID: msg.ScanTaskID,
			IP:         r.IP,
		}
		if r.Err != nil {
			report.Status = "error"
			report.ErrorMsg = r.Err.Error()
		} else if r.Data != nil {
			sd := r.Data.(*scanData)
			report.Status = "found"
			report.Brand = sd.Brand
			report.MAC = sd.Info.MAC
			report.MinerType = sd.Info.MinerType
			report.Hostname = sd.Info.Hostname
			report.Version = sd.Info.FirmwareVersion
		}
		reports = append(reports, report)
	}

	if len(reports) > 0 {
		if err := reporter.ReportScanResults(reports); err != nil {
			config.Logger.Error("report scan results failed", zap.Error(err))
			return err
		}
		config.Logger.Info("scan results sent",
			zap.Int("total", len(reports)),
			zap.Int64("scan_task_id", msg.ScanTaskID),
		)
	}

	return nil
}

type scanData struct {
	Info  *minerapi.UnifiedSystemInfo
	Brand string
}

// scanMinerIP probes a miner IP. If auth is provided, uses it for direct CGI
// calls. If a brand is specified without auth, uses the adapter with default
// credentials. Otherwise tries auto-detection.
func scanMinerIP(ip, hintBrand string, auth *minerapi.RequestAuth) (*minerapi.UnifiedSystemInfo, string, error) {
	if auth != nil {
		info, err := minerapi.GetSystemInfoWithAuth(ip, auth)
		if err == nil {
			brand := hintBrand
			if brand == "" {
				brand = "unknown"
			}
			return &minerapi.UnifiedSystemInfo{
				MinerType:       info.MinerType,
				Brand:           brand,
				MAC:             info.Macaddr,
				Hostname:        info.Hostname,
				IPAddress:       info.Ipaddress,
				FirmwareVersion: info.SystemFilesystemVersion,
				KernelVersion:   info.SystemKernelVersion,
				CgminerVersion:  info.CgminerVersion,
			}, brand, nil
		}
		return nil, "", fmt.Errorf("scan with brand auth failed for %s: %w", ip, err)
	}

	if hintBrand != "" {
		adapter, ok := minerapi.GetAdapter(hintBrand)
		if ok {
			info, err := adapter.GetSystemInfo(ip)
			if err == nil {
				return info, adapter.BrandCode(), nil
			}
		}
	}

	adapter, found := minerapi.DetectBrand(ip)
	if found {
		info, err := adapter.GetSystemInfo(ip)
		if err == nil {
			return info, adapter.BrandCode(), nil
		}
		return nil, "", err
	}

	return nil, "", fmt.Errorf("no adapter could detect miner at %s", ip)
}
