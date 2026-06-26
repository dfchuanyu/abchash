package farm

import (
	"encoding/json"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"

	"cloud-platform/backend/internal/shared/db"
	"cloud-platform/backend/internal/shared/logger"
	"cloud-platform/backend/internal/shared/rabbitmq"

	"go.uber.org/zap"
	"xorm.io/xorm"
)

// CodeFromHostname extracts the miner model code from a hostname string.
// e.g. "VolcMiner D1" → "D1", "VolcMiner D1 Mini Pre" → "D1 Mini Pre"
func CodeFromHostname(hostname string) string {
	hostname = strings.TrimSpace(hostname)
	if hostname == "" {
		return ""
	}
	prefixes := []string{"VolcMiner ", "Volcminer ", "volcminer "}
	for _, p := range prefixes {
		if strings.HasPrefix(hostname, p) {
			return strings.TrimSpace(hostname[len(p):])
		}
	}
	return ""
}

// syncCodeFromHostname updates the miner's code field if it's empty and can be derived from hostname.
func syncCodeFromHostname(miner *MinerResource) bool {
	if miner.Code != "" || miner.Hostname == "" {
		return false
	}
	code := CodeFromHostname(miner.Hostname)
	if code == "" {
		return false
	}
	miner.Code = code
	return true
}

// ===== Distribute: CloudMiner 调用，为合约分配物理矿机 =====

type DistributeRequest struct {
	ContractNo string `json:"contract_no"`
	Email      string `json:"email"`
	FarmCode   string `json:"farm_code"`
	MinerCode  string `json:"code"`
}

type DistributeResponse struct {
	ResourceNo string `json:"resource_no"`
	IP         string `json:"ip"`
	MAC        string `json:"mac"`
}

func DistributeMiner(req *DistributeRequest) (*DistributeResponse, error) {
	primaryFarm, err := GetFarmByCode(req.FarmCode)
	if err != nil || primaryFarm == nil {
		return nil, fmt.Errorf("farm not found: %s", req.FarmCode)
	}

	// Build candidate farm list: primary farm first, then fallback farms
	candidateFarms := []*Farm{primaryFarm}
	fallbacks, _ := FindFarmsWithUnboundMiner(req.MinerCode, primaryFarm.ID)
	candidateFarms = append(candidateFarms, fallbacks...)

	var resp *DistributeResponse
	var lastErr error

	for _, f := range candidateFarms {
		lastErr = db.Transaction(func(session *xorm.Session) error {
			// 确保 contract_no 没有被使用
			exist := &MinerResource{}
			if has, _ := session.Where("no = ?", req.ContractNo).ForUpdate().Get(exist); has {
				return fmt.Errorf("resource_no already in use")
			}

			// 行锁查找空闲矿机
			miner, err := FindUnboundMinerForUpdate(session, f.ID, req.MinerCode)
			if err != nil || miner == nil {
				return fmt.Errorf("no available unbound miner in farm %s, code %s", f.Code, req.MinerCode)
			}

			miner.No = req.ContractNo
			miner.Email = req.Email
			miner.ContractNo = req.ContractNo
			miner.Status = string(MinerResourceBound)

			if _, err := session.ID(miner.ID).
				Cols("no", "email", "contract_no", "status", "updated_at").
				Update(miner); err != nil {
				return fmt.Errorf("bind miner: %w", err)
			}

			resp = &DistributeResponse{
				ResourceNo: miner.No,
				IP:         miner.IP,
				MAC:        miner.MAC,
			}
			return nil
		})

		if lastErr == nil {
			farmCode := f.Code
			if f.ID != primaryFarm.ID {
				logger.Info("miner distributed via cross-farm fallback",
					zap.String("primary_farm", req.FarmCode),
					zap.String("actual_farm", farmCode),
				)
			}
			logger.Info("miner distributed",
				zap.String("resource_no", resp.ResourceNo),
				zap.String("ip", resp.IP),
				zap.String("contract_no", req.ContractNo),
				zap.String("farm", farmCode),
			)
			return resp, nil
		}

		// "resource_no already in use" is a hard error, don't try other farms
		if lastErr.Error() == "resource_no already in use" {
			return nil, lastErr
		}
	}

	return nil, fmt.Errorf("no available unbound miner for code %s across all farms (last: %v)", req.MinerCode, lastErr)
}

// ReDistributeMiner unbinds the old miner (if any) and assigns a new one,
// all within a single transaction to prevent races.
func ReDistributeMiner(req *DistributeRequest) (*DistributeResponse, error) {
	farm, err := GetFarmByCode(req.FarmCode)
	if err != nil || farm == nil {
		return nil, fmt.Errorf("farm not found: %s", req.FarmCode)
	}

	var resp *DistributeResponse
	err = db.Transaction(func(session *xorm.Session) error {
		// Unbind old miner bound to this contract (if any)
		old := &MinerResource{}
		if has, _ := session.Where("no = ?", req.ContractNo).ForUpdate().Get(old); has {
			old.No = ""
			old.Email = ""
			old.ContractNo = ""
			old.Status = string(MinerResourceUnbound)
			old.MinerConf = ""
			old.MinerAlgo = ""
			if _, err := session.ID(old.ID).
				Cols("no", "email", "contract_no", "status", "miner_conf", "miner_algo", "updated_at").
				Update(old); err != nil {
				return fmt.Errorf("release old miner: %w", err)
			}
		}

		// 行锁查找新的空闲矿机
		miner, err := FindUnboundMinerForUpdate(session, farm.ID, req.MinerCode)
		if err != nil || miner == nil {
			return fmt.Errorf("no available unbound miner in farm %s, code %s", req.FarmCode, req.MinerCode)
		}

		miner.No = req.ContractNo
		miner.Email = req.Email
		miner.ContractNo = req.ContractNo
		miner.Status = string(MinerResourceBound)

		if _, err := session.ID(miner.ID).
			Cols("no", "email", "contract_no", "status", "updated_at").
			Update(miner); err != nil {
			return fmt.Errorf("bind miner: %w", err)
		}

		resp = &DistributeResponse{
			ResourceNo: miner.No,
			IP:         miner.IP,
			MAC:        miner.MAC,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	logger.Info("miner redistributed",
		zap.String("resource_no", resp.ResourceNo),
		zap.String("ip", resp.IP),
		zap.String("contract_no", req.ContractNo),
	)
	return resp, nil
}

// ReleaseMinerResource unbinds a physical miner from its contract,
// resetting it to unbound status so it can be reassigned.
func ReleaseMinerResource(resourceNo string) error {
	miner, err := GetMinerResourceByNo(resourceNo)
	if err != nil || miner == nil {
		return fmt.Errorf("miner resource not found: %s", resourceNo)
	}

	miner.No = ""
	miner.Email = ""
	miner.ContractNo = ""
	miner.Status = string(MinerResourceUnbound)
	miner.MinerConf = ""
	miner.MinerAlgo = ""

	if err := UpdateMinerResource(miner); err != nil {
		return fmt.Errorf("release miner resource: %w", err)
	}

	logger.Info("miner resource released",
		zap.String("resource_no", resourceNo),
		zap.String("ip", miner.IP),
	)
	return nil
}

// ===== SetStrategy: 接收策略配置，记录事件，发布到 RabbitMQ =====

type SetStrategyRequest struct {
	No           string            `json:"no"`
	Email        string            `json:"email"`
	Strategy     map[string]string `json:"strategy"`
	ForceUpgrade bool              `json:"force_upgrade"`
}

func SetMinerStrategy(req *SetStrategyRequest) error {
	miner, err := GetMinerResourceByNo(req.No)
	if err != nil || miner == nil {
		return fmt.Errorf("miner resource not found: %s", req.No)
	}

	algo := req.Strategy["_bb_coin_type"]
	if algo == "" {
		return fmt.Errorf("missing _bb_coin_type in strategy")
	}

	// Record the config change event
	beforeConf := miner.MinerConf
	strategyJSON, _ := json.Marshal(req.Strategy)

	if err := CreateMinerEvent(&MinerEvent{
		MinerResourceID: miner.ID,
		No:              miner.No,
		IP:              miner.IP,
		MAC:             miner.MAC,
		Source:          "api",
		BeforeConf:      beforeConf,
		AfterConf:       string(strategyJSON),
		Strategy:        string(strategyJSON),
	}); err != nil {
		logger.Error("create miner event failed", zap.Error(err))
	}

	// Find firmware bit for the algo
	bit, _ := GetMinerBit(algo, miner.Code)

	// Get farm info (needed for freq lookup and queue routing)
	farmObj, _ := GetFarmByID(miner.FarmID)
	farmCode := ""
	if farmObj != nil {
		farmCode = farmObj.Code
	}

	logger.Info("SetMinerStrategy: miner lookup",
		zap.String("no", miner.No),
		zap.String("ip", miner.IP),
		zap.String("brand", miner.Brand),
		zap.String("code", miner.Code),
		zap.Int64("farm_id", miner.FarmID),
		zap.String("farm_code", farmCode),
		zap.String("algo", algo),
	)

	if miner.IP == "" {
		logger.Error("SetMinerStrategy: miner has no IP, cannot push conf", zap.String("no", miner.No))
		return fmt.Errorf("miner %s has no IP address", miner.No)
	}
	if farmCode == "" {
		logger.Error("SetMinerStrategy: miner has no farm code, cannot route message",
			zap.String("no", miner.No), zap.Int64("farm_id", miner.FarmID))
		return fmt.Errorf("miner %s has no farm assigned", miner.No)
	}

	// Apply per-farm per-model frequency/voltage overrides
	if freqProfile := LookupMinerFreq(farmCode, algo, miner.Code); freqProfile != nil {
		if freqProfile.Freq != "" {
			req.Strategy["_bb_freq"] = freqProfile.Freq
		}
		if freqProfile.Voltage != "" {
			req.Strategy["_bb_voltage_customize_value"] = freqProfile.Voltage
		}
		if freqProfile.SramVoltage != "" {
			req.Strategy["_bb_ema"] = freqProfile.SramVoltage
		}
		if freqProfile.MemParam != "" {
			req.Strategy["_bb_ema"] = freqProfile.MemParam
		}
		logger.Info("applied freq profile override",
			zap.String("no", miner.No),
			zap.String("farm_code", farmCode),
			zap.String("code", miner.Code),
			zap.String("freq", freqProfile.Freq),
			zap.String("voltage", freqProfile.Voltage),
		)
		strategyJSON, _ = json.Marshal(req.Strategy)
	}

	// Encode strategy as key=value& format
	strategyStr := encodeStrategy(req.Strategy)

	// Update miner algo
	miner.MinerAlgo = algo
	miner.MinerConf = string(strategyJSON)
	if bit != nil {
		miner.CurrentVersion = bit.Version
	}
	_ = UpdateMinerResource(miner)

	// Look up brand credentials for authenticated conf push
	brandUsername := ""
	brandPassword := ""
	brandAuthType := ""
	if miner.Brand != "" {
		if brandObj, err := GetMinerBrandByCode(miner.Brand); err == nil && brandObj != nil {
			brandUsername = brandObj.DefaultUser
			brandPassword = brandObj.DefaultPass
			brandAuthType = brandObj.AuthType
		}
	}

	// Publish to RabbitMQ
	msg := map[string]interface{}{
		"ips":           miner.IP,
		"farm_code":     farmCode,
		"force_upgrade": req.ForceUpgrade,
		"category":      "minerconf",
		"algo":          algo,
		"strategy_data": strategyStr,
		"code":          miner.Code,
		"brand":         miner.Brand,
		"username":      brandUsername,
		"password":      brandPassword,
		"auth_type":     brandAuthType,
	}
	if bit != nil {
		msg["file_url"] = bit.URL
		msg["version"] = bit.Version
		msg["file_check_sum"] = bit.Checksum
	}

	if err := rabbitmq.Publish(FarmQueue(QueueMinerUpgrade, farmCode), msg); err != nil {
		logger.Error("publish miner_upgrade failed", zap.Error(err))
		return fmt.Errorf("publish to queue failed: %w", err)
	}

	logger.Info("strategy published to miner_upgrade queue",
		zap.String("no", miner.No),
		zap.String("algo", algo),
		zap.String("farm_code", farmCode),
	)
	return nil
}

func encodeStrategy(s map[string]string) string {
	vals := url.Values{}
	for k, v := range s {
		vals.Set(k, v)
	}
	return vals.Encode()
}

// ===== GetMinerStatus: 查询矿机实时状态 =====

func GetMinerCurrentStatus(no string) (*MinerResource, error) {
	return GetMinerResourceByNo(no)
}

// ===== ReportStatus: Agent 上报矿机状态 =====

type ReportStatusRequest struct {
	FarmCode        string  `json:"farm_code"`
	No              string  `json:"no"`
	IP              string  `json:"ip"`
	MAC             string  `json:"mac"`
	Brand           string  `json:"brand"`
	MinerType       string  `json:"miner_type"`
	Hostname        string  `json:"hostname"`
	GHs5s           float64 `json:"ghs5s"`
	GHsAv           float64 `json:"ghsav"`
	Accepted        int64   `json:"accepted"`
	Rejected        int64   `json:"rejected"`
	HW              int64   `json:"hw"`
	Elapsed         int64   `json:"elapsed"`
	PoolIndex       int     `json:"pool_index"`
	MinerConf       string  `json:"miner_conf"`
	ErrorCode       int     `json:"error_code"`
	Power           string  `json:"power"`
	Voltage         string  `json:"voltage"`
	Current         string  `json:"current"`
	RunningMode     string  `json:"running_mode"`
	CoinType        string  `json:"coin_type"`
	Freq            string  `json:"freq"`
	FirmwareVersion string  `json:"firmware_version"`
	ChainInfo       string  `json:"chain_info"`
	FanInfo         string  `json:"fan_info"`
	PoolInfo        string  `json:"pool_info"`
	NetworkConf     string  `json:"network_conf"`
}

func ReportMinerStatus(req *ReportStatusRequest) error {
	// Try to find miner by No first, then by IP+FarmCode
	var miner *MinerResource
	var err error
	if req.No != "" {
		miner, err = GetMinerResourceByNo(req.No)
	}
	if miner == nil && req.IP != "" {
		miner, err = GetMinerResourceByIP(req.IP)
	}
	if err != nil || miner == nil {
		logger.Warn("ReportMinerStatus: miner not found",
			zap.String("no", req.No),
			zap.String("ip", req.IP),
			zap.String("farm_code", req.FarmCode),
		)
		return fmt.Errorf("miner not found: no=%s ip=%s", req.No, req.IP)
	}

	// Some firmwares report overall ghs as 0 but provide per-chain rates in chain_info.
	if g5s, gav, changed := fillGHsFromChainInfo(req.GHs5s, req.GHsAv, req.ChainInfo); changed {
		req.GHs5s, req.GHsAv = g5s, gav
	}

	logger.Info("ReportMinerStatus: updating miner",
		zap.Int64("miner_id", miner.ID),
		zap.String("ip", req.IP),
		zap.String("status_before", miner.Status),
		zap.Float64("ghs5s", req.GHs5s),
		zap.Float64("ghsav", req.GHsAv),
	)

	now := time.Now()

	return db.Transaction(func(session *xorm.Session) error {
		miner.GHs5s = req.GHs5s
		miner.GHsAv = req.GHsAv
		miner.Elapsed = req.Elapsed
		miner.ErrorCode = req.ErrorCode
		miner.HeartbeatTime = &now
		if req.IP != "" {
			miner.IP = req.IP
		}
		if req.MAC != "" {
			miner.MAC = req.MAC
		}
		if req.Brand != "" {
			miner.Brand = req.Brand
		}
		if req.MinerType != "" {
			miner.MinerType = req.MinerType
		}
		if req.Hostname != "" {
			miner.Hostname = req.Hostname
			syncCodeFromHostname(miner)
		}
		miner.Power = req.Power
		miner.Voltage = req.Voltage
		miner.Current = req.Current
		miner.RunningMode = req.RunningMode
		if req.CoinType != "" {
			miner.CoinType = req.CoinType
		}
		if req.Freq != "" {
			miner.Freq = req.Freq
		}
		if req.FirmwareVersion != "" {
			miner.FirmwareVersion = req.FirmwareVersion
		}
		if req.ChainInfo != "" {
			miner.ChainInfo = req.ChainInfo
		}
		if req.FanInfo != "" {
			miner.FanInfo = req.FanInfo
		}
		if req.PoolInfo != "" {
			miner.PoolInfo = req.PoolInfo
		}
		if req.NetworkConf != "" {
			miner.NetworkConf = req.NetworkConf
		}
		if req.MinerConf != "" {
			miner.CurrentConf = req.MinerConf
		}

		// If the miner was marked offline/maintain, restore it to bound now that it's reporting again.
		if miner.Status == string(MinerResourceMaintain) || miner.Status == string(MinerResourceDownline) {
			miner.Status = string(MinerResourceBound)
		}

		updateCols := []string{
			"ghs5s", "ghsav", "elapsed", "error_code", "heartbeat_time",
			"ip", "mac", "brand", "miner_type", "hostname", "code", "power", "voltage", "current",
			"running_mode", "coin_type", "freq", "firmware_version",
			"chain_info", "fan_info", "pool_info", "network_conf", "current_conf", "status", "updated_at",
		}
		if _, err := session.ID(miner.ID).Cols(updateCols...).Update(miner); err != nil {
			return err
		}

		status := &MinerStatus{
			MinerResourceID: miner.ID,
			GHs5s:           req.GHs5s,
			GHsAv:           req.GHsAv,
			Accepted:        req.Accepted,
			Rejected:        req.Rejected,
			HW:              req.HW,
			Elapsed:         req.Elapsed,
			PoolIndex:       req.PoolIndex,
			// Store the latest device config on MinerResource.CurrentConf; avoid bloating the status history table.
			MinerConf: "",
			Power:     req.Power,
			Voltage:   req.Voltage,
			Current:   req.Current,
			ChainInfo: req.ChainInfo,
			FanInfo:   req.FanInfo,
		}
		if _, err := session.Insert(status); err != nil {
			return err
		}

		return nil
	})
}

// ===== PollMinerStatus: 向 Agent 发送单台矿机状态查询指令 =====

// PollMinerStatus publishes a miner_status job for a single miner so the agent
// fetches its current status immediately, without waiting for the cron cycle.
func PollMinerStatus(minerID int64) error {
	miner, err := GetMinerResourceByID(minerID)
	if err != nil || miner == nil {
		return fmt.Errorf("miner not found: %d", minerID)
	}
	if miner.IP == "" {
		return fmt.Errorf("miner %d has no IP address", minerID)
	}

	f, err := GetFarmByID(miner.FarmID)
	if err != nil || f == nil {
		return fmt.Errorf("farm not found for miner %d", minerID)
	}

	type ipRangeMsg struct {
		IPR      string `json:"ipr"`
		Brand    string `json:"brand,omitempty"`
		Username string `json:"username,omitempty"`
		Password string `json:"password,omitempty"`
		AuthType string `json:"auth_type,omitempty"`
		Port     int    `json:"port,omitempty"`
	}
	entry := ipRangeMsg{IPR: miner.IP, Brand: miner.Brand}
	if miner.Brand != "" {
		if b, err := GetMinerBrandByCode(miner.Brand); err == nil && b != nil {
			entry.Username = b.DefaultUser
			entry.Password = b.DefaultPass
			entry.AuthType = b.AuthType
			if b.DefaultPort > 0 && b.DefaultPort != 80 {
				entry.Port = b.DefaultPort
			}
		}
	}

	msg := map[string]interface{}{
		"ips":          []ipRangeMsg{entry},
		"farm_code":    f.Code,
		"include_conf": true,
	}
	return rabbitmq.Publish(FarmQueue(QueueMinerStatus, f.Code), msg)
}

// ===== ScanFarmMiners: 向 Agent 发送状态扫描指令 =====

func ScanFarmMiners(farmID int64) error {
	f, err := GetFarmByID(farmID)
	if err != nil || f == nil {
		return fmt.Errorf("farm not found")
	}

	ranges, err := GetIpRangesByFarmID(farmID)
	if err != nil {
		return err
	}

	type ipRangeMsg struct {
		BeginIP  string `json:"begin_ip"`
		EndIP    string `json:"end_ip"`
		Brand    string `json:"brand,omitempty"`
		Username string `json:"username,omitempty"`
		Password string `json:"password,omitempty"`
		AuthType string `json:"auth_type,omitempty"`
		Port     int    `json:"port,omitempty"`
	}

	// Cache brand credentials.
	brandCache := make(map[string]*MinerBrand)

	var ipRanges []ipRangeMsg
	for _, r := range ranges {
		if r.BeginIP == "" || r.EndIP == "" {
			continue
		}
		beginFull, endFull := r.BeginIP, r.EndIP
		if !strings.Contains(r.BeginIP, ".") && r.BaseIP != "" {
			beginFull = r.BaseIP + "." + r.BeginIP
			endFull = r.BaseIP + "." + r.EndIP
		}
		entry := ipRangeMsg{BeginIP: beginFull, EndIP: endFull, Brand: r.BrandCode}
		if r.BrandCode != "" {
			if _, ok := brandCache[r.BrandCode]; !ok {
				if b, err := GetMinerBrandByCode(r.BrandCode); err == nil && b != nil {
					brandCache[r.BrandCode] = b
				}
			}
			if b, ok := brandCache[r.BrandCode]; ok {
				entry.Username = b.DefaultUser
				entry.Password = b.DefaultPass
				entry.AuthType = b.AuthType
				if b.DefaultPort > 0 && b.DefaultPort != 80 {
					entry.Port = b.DefaultPort
				}
			}
		}
		ipRanges = append(ipRanges, entry)
	}

	if len(ipRanges) == 0 {
		return nil
	}

	msg := map[string]interface{}{
		"ips":          ipRanges,
		"farm_code":    f.Code,
		"include_conf": true,
	}
	if err := rabbitmq.Publish(FarmQueue(QueueMinerStatus, f.Code), msg); err != nil {
		logger.Error("publish miner_status failed",
			zap.String("farm_code", f.Code),
			zap.Error(err),
		)
		return err
	}

	return nil
}

// generateIPs expands an IP range [beginIP, endIP] into every individual IP address.
func generateIPs(beginIP, endIP string) []string {
	if beginIP == "" || endIP == "" {
		return nil
	}
	begin := net.ParseIP(beginIP).To4()
	end := net.ParseIP(endIP).To4()
	if begin == nil || end == nil {
		return nil
	}
	beginN := uint32(begin[0])<<24 | uint32(begin[1])<<16 | uint32(begin[2])<<8 | uint32(begin[3])
	endN := uint32(end[0])<<24 | uint32(end[1])<<16 | uint32(end[2])<<8 | uint32(end[3])
	if endN < beginN {
		beginN, endN = endN, beginN
	}
	ips := make([]string, 0, endN-beginN+1)
	for n := beginN; n <= endN; n++ {
		ips = append(ips, fmt.Sprintf("%d.%d.%d.%d", n>>24&0xFF, n>>16&0xFF, n>>8&0xFF, n&0xFF))
	}
	return ips
}

// ===== UpgradeFirmware: 向 Agent 发送固件升级指令 =====

type UpgradeRequest struct {
	MinerResourceID int64  `json:"miner_resource_id"`
	Category        string `json:"category"` // rootfs, bit
}

func UpgradeMinerFirmware(req *UpgradeRequest) error {
	miner, err := GetMinerResourceByID(req.MinerResourceID)
	if err != nil || miner == nil {
		return fmt.Errorf("miner not found")
	}

	f, _ := GetFarmByID(miner.FarmID)
	farmCode := ""
	if f != nil {
		farmCode = f.Code
	}

	msg := map[string]interface{}{
		"ips":       miner.IP,
		"farm_code": farmCode,
		"category":  req.Category,
		"code":      miner.Code,
	}

	switch req.Category {
	case "rootfs":
		rootfsList, _ := GetAllRootfs()
		if len(rootfsList) > 0 {
			latest := rootfsList[0]
			msg["file_url"] = latest.URL
			msg["version"] = latest.Version
			msg["file_check_sum"] = latest.Checksum
		}
	case "bit":
		if miner.MinerAlgo != "" {
			bit, _ := GetMinerBit(miner.MinerAlgo, miner.Code)
			if bit != nil {
				msg["file_url"] = bit.URL
				msg["version"] = bit.Version
				msg["file_check_sum"] = bit.Checksum
			}
		}
	}

	return rabbitmq.Publish(FarmQueue(QueueMinerUpgrade, farmCode), msg)
}

// ===== 矿机开关机控制 =====

func ShutdownMiner(resourceNo, reason string) error {
	miner, err := GetMinerResourceByNo(resourceNo)
	if err != nil || miner == nil {
		return fmt.Errorf("miner resource not found: %s", resourceNo)
	}

	if err := CreateShutdownRecord(&ShutdownRecord{
		MinerResourceID: miner.ID,
		Status:          "shutdown",
		Reason:          reason,
	}); err != nil {
		logger.Error("create shutdown record failed", zap.Error(err))
	}

	f, _ := GetFarmByID(miner.FarmID)
	farmCode := ""
	if f != nil {
		farmCode = f.Code
	}

	msg := map[string]interface{}{
		"ips":       miner.IP,
		"farm_code": farmCode,
		"category":  "shutdown",
		"code":      miner.Code,
	}
	if err := rabbitmq.Publish(FarmQueue(QueueMinerUpgrade, farmCode), msg); err != nil {
		logger.Error("publish shutdown command failed", zap.Error(err))
		return fmt.Errorf("publish shutdown failed: %w", err)
	}

	miner.Status = string(MinerResourceMaintain)
	_ = UpdateMinerResource(miner)

	logger.Info("miner shutdown command sent", zap.String("resource_no", resourceNo))
	return nil
}

func StartMiner(resourceNo string) error {
	miner, err := GetMinerResourceByNo(resourceNo)
	if err != nil || miner == nil {
		return fmt.Errorf("miner resource not found: %s", resourceNo)
	}

	if err := CreateShutdownRecord(&ShutdownRecord{
		MinerResourceID: miner.ID,
		Status:          "started",
		Reason:          "user restart",
	}); err != nil {
		logger.Error("create start record failed", zap.Error(err))
	}

	f, _ := GetFarmByID(miner.FarmID)
	farmCode := ""
	if f != nil {
		farmCode = f.Code
	}

	msg := map[string]interface{}{
		"ips":       miner.IP,
		"farm_code": farmCode,
		"category":  "start",
		"code":      miner.Code,
	}
	if err := rabbitmq.Publish(FarmQueue(QueueMinerUpgrade, farmCode), msg); err != nil {
		logger.Error("publish start command failed", zap.Error(err))
		return fmt.Errorf("publish start failed: %w", err)
	}

	miner.Status = string(MinerResourceBound)
	_ = UpdateMinerResource(miner)

	logger.Info("miner start command sent", zap.String("resource_no", resourceNo))
	return nil
}

func GetShutdownRecordsByMinerID(minerResourceID int64) ([]*ShutdownRecord, error) {
	return GetShutdownRecords(minerResourceID)
}

// ===== VolcMiner 扩展操作 =====

// ControlMiner sends a control command to the agent via RabbitMQ.
func ControlMiner(minerID int64, action string, params map[string]string) error {
	miner, err := GetMinerResourceByID(minerID)
	if err != nil || miner == nil {
		return fmt.Errorf("miner not found: %d", minerID)
	}

	f, _ := GetFarmByID(miner.FarmID)
	farmCode := ""
	if f != nil {
		farmCode = f.Code
	}

	msg := map[string]interface{}{
		"ip":        miner.IP,
		"farm_code": farmCode,
		"action":    action,
		"brand":     miner.Brand,
	}
	for k, v := range params {
		msg[k] = v
	}

	return rabbitmq.Publish(FarmQueue(QueueMinerControl, farmCode), msg)
}

// SetMinerNetwork sends a network configuration command to the agent.
func SetMinerNetwork(minerID int64, req map[string]string) error {
	miner, err := GetMinerResourceByID(minerID)
	if err != nil || miner == nil {
		return fmt.Errorf("miner not found: %d", minerID)
	}

	f, _ := GetFarmByID(miner.FarmID)
	farmCode := ""
	if f != nil {
		farmCode = f.Code
	}

	msg := map[string]interface{}{
		"ip":        miner.IP,
		"farm_code": farmCode,
		"brand":     miner.Brand,
	}
	for k, v := range req {
		msg[k] = v
	}

	return rabbitmq.Publish(FarmQueue(QueueMinerNetwork, farmCode), msg)
}

// BatchControl sends a control command to multiple miners.
func BatchControl(minerIDs []int64, action string, params map[string]string) (int, int) {
	success, failed := 0, 0
	for _, id := range minerIDs {
		if err := ControlMiner(id, action, params); err != nil {
			logger.Error("batch control failed",
				zap.Int64("miner_id", id),
				zap.String("action", action),
				zap.Error(err),
			)
			failed++
		} else {
			success++
		}
	}
	return success, failed
}

// BatchUpgrade sends firmware upgrade commands to multiple miners.
func BatchUpgrade(minerIDs []int64, category string) (int, int) {
	success, failed := 0, 0
	for _, id := range minerIDs {
		if err := UpgradeMinerFirmware(&UpgradeRequest{
			MinerResourceID: id,
			Category:        category,
		}); err != nil {
			failed++
		} else {
			success++
		}
	}
	return success, failed
}

// BatchSetStrategy sends strategy config to multiple miners.
func BatchSetStrategy(minerIDs []int64, strategy map[string]string, forceUpgrade bool) (int, int) {
	success, failed := 0, 0
	for _, id := range minerIDs {
		miner, err := GetMinerResourceByID(id)
		if err != nil || miner == nil {
			failed++
			continue
		}
		if err := SetMinerStrategy(&SetStrategyRequest{
			No:           miner.No,
			Strategy:     strategy,
			ForceUpgrade: forceUpgrade,
		}); err != nil {
			failed++
		} else {
			success++
		}
	}
	return success, failed
}

// InitiateScanTask creates a scan task and publishes scan jobs for a farm.
func InitiateScanTask(farmID int64) (*ScanTask, error) {
	f, err := GetFarmByID(farmID)
	if err != nil || f == nil {
		return nil, fmt.Errorf("farm not found")
	}

	task := &ScanTask{
		FarmID: farmID,
		Status: "running",
	}
	if err := CreateScanTask(task); err != nil {
		return nil, err
	}

	ranges, _ := GetIpRangesByFarmID(farmID)
	for _, r := range ranges {
		beginFull, endFull := r.BeginIP, r.EndIP
		if !strings.Contains(r.BeginIP, ".") && r.BaseIP != "" {
			beginFull = r.BaseIP + "." + r.BeginIP
			endFull = r.BaseIP + "." + r.EndIP
		}
		ips := generateIPs(beginFull, endFull)
		if len(ips) == 0 {
			continue
		}
		msg := map[string]interface{}{
			"ips":          ips,
			"farm_code":    f.Code,
			"scan_task_id": task.ID,
			"brand":        r.BrandCode,
		}
		if r.BrandCode != "" {
			if brand, _ := GetMinerBrandByCode(r.BrandCode); brand != nil {
				msg["username"] = brand.DefaultUser
				msg["password"] = brand.DefaultPass
				msg["auth_type"] = brand.AuthType
				if brand.DefaultPort > 0 {
					msg["port"] = brand.DefaultPort
				}
			}
		}
		if err := rabbitmq.Publish(FarmQueue(QueueScanMiners, f.Code), msg); err != nil {
			logger.Error("publish scan_miners failed", zap.Error(err))
		}
	}

	return task, nil
}

// parseElapsedSeconds converts a firmware-reported elapsed string to total seconds.
// Handles formats like: "23h8m2s", "0s", "3600", "3600s", "1h30m", etc.
func parseElapsedSeconds(s string) int64 {
	if s == "" {
		return 0
	}
	s = strings.TrimSpace(s)
	if s == "0" || s == "0s" || s == "0m" || s == "0h" {
		return 0
	}
	if n, err := strconv.ParseInt(s, 10, 64); err == nil {
		return n
	}
	if strings.HasSuffix(s, "s") && !strings.Contains(s, "h") && !strings.Contains(s, "m") {
		if n, err := strconv.ParseInt(s[:len(s)-1], 10, 64); err == nil {
			return n
		}
	}
	var total int64
	remaining := s
	if idx := strings.Index(remaining, "h"); idx > 0 {
		if h, err := strconv.ParseInt(remaining[:idx], 10, 64); err == nil {
			total += h * 3600
		}
		remaining = remaining[idx+1:]
	}
	if idx := strings.Index(remaining, "m"); idx > 0 {
		if m, err := strconv.ParseInt(remaining[:idx], 10, 64); err == nil {
			total += m * 60
		}
		remaining = remaining[idx+1:]
	}
	if idx := strings.Index(remaining, "s"); idx > 0 {
		if sec, err := strconv.ParseInt(remaining[:idx], 10, 64); err == nil {
			total += sec
		}
	}
	return total
}
