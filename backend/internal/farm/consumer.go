package farm

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"cloud-platform/backend/internal/shared/db"
	"cloud-platform/backend/internal/shared/logger"
	"cloud-platform/backend/internal/shared/rabbitmq"

	"go.uber.org/zap"
)

const (
	QueueMinerUpgrade       = "miner_upgrade"
	QueueMinerStatus        = "miner_status"
	QueueScanMiners         = "scan_miners"
	QueueAgentResult        = "agent_result"
	QueueMinerControl       = "miner_control"
	QueueMinerNetwork       = "miner_network"
	QueueAgentStatusReport  = "agent_status_report"
	QueueAgentScanResult    = "agent_scan_result"
	QueueAgentHeartbeat     = "agent_heartbeat"
	QueueAgentUpgradeResult = "agent_upgrade_result"
)

// FarmQueue returns a farm-specific queue name: "{base}.{farmCode}".
// Task queues (Farm→Agent) use this to route messages to the correct agent.
func FarmQueue(base, farmCode string) string {
	return fmt.Sprintf("%s.%s", base, farmCode)
}

type AgentResultMessage struct {
	AgentID   string      `json:"agent_id"`
	FarmCode  string      `json:"farm_code"`
	Category  string      `json:"category"`
	IP        string      `json:"ip"`
	MAC       string      `json:"mac"`
	Success   bool        `json:"success"`
	ErrorCode int         `json:"error_code"`
	ErrorMsg  string      `json:"error_msg"`
	Data      interface{} `json:"data"`
}

type AgentMinerStatusReport struct {
	AgentID         string `json:"agent_id"`
	FarmCode        string `json:"farm_code"`
	IP              string `json:"ip"`
	MAC             string `json:"mac"`
	Brand           string `json:"brand"`
	MinerType       string `json:"miner_type"`
	Hostname        string `json:"hostname"`
	GHs5s           string `json:"ghs5s"`
	GHsAv           string `json:"ghsav"`
	Elapsed         string `json:"elapsed"`
	Power           string `json:"power"`
	Voltage         string `json:"voltage"`
	Current         string `json:"current"`
	RunningMode     string `json:"running_mode"`
	CoinType        string `json:"coin_type"`
	Freq            string `json:"freq"`
	FirmwareVersion string `json:"firmware_version"`
	ChainInfo       string `json:"chain_info"`
	FanInfo         string `json:"fan_info"`
	PoolInfo        string `json:"pool_info"`
	NetworkConf     string `json:"network_conf"`
	MinerConf       string `json:"miner_conf"`
	Accepted        string `json:"accepted"`
	Rejected        string `json:"rejected"`
	HW              string `json:"hw"`
	ErrorCode       int    `json:"error_code"`
}

type AgentScanResultReport struct {
	AgentID    string `json:"agent_id"`
	FarmCode   string `json:"farm_code"`
	ScanTaskID int64  `json:"scan_task_id"`
	IP         string `json:"ip"`
	MAC        string `json:"mac"`
	Brand      string `json:"brand"`
	MinerType  string `json:"miner_type"`
	Hostname   string `json:"hostname"`
	Version    string `json:"version"`
	Status     string `json:"status"`
	ErrorMsg   string `json:"error_msg"`
}

func StartConsumers() error {
	consumers := []struct {
		queue   string
		handler func(body []byte) error
	}{
		{QueueAgentResult, handleAgentResultMsg},
		{QueueAgentStatusReport, handleAgentStatusReportMsg},
		{QueueAgentScanResult, handleAgentScanResultMsg},
		{QueueAgentHeartbeat, handleAgentHeartbeatMsg},
		{QueueAgentUpgradeResult, handleAgentUpgradeResultMsg},
	}

	for _, c := range consumers {
		if err := rabbitmq.Consume(c.queue, c.handler); err != nil {
			return fmt.Errorf("consume %s: %w", c.queue, err)
		}
		logger.Info("started consumer", zap.String("queue", c.queue))
	}
	return nil
}

// handleAgentResultMsg processes task result messages from the agent
func handleAgentResultMsg(body []byte) error {
	var msg AgentResultMessage
	if err := json.Unmarshal(body, &msg); err != nil {
		logger.Error("invalid agent_result message", zap.Error(err))
		return nil
	}

	logger.Info("agent result received",
		zap.String("farm_code", msg.FarmCode),
		zap.String("category", msg.Category),
		zap.String("ip", msg.IP),
		zap.Bool("success", msg.Success),
	)

	switch msg.Category {
	case "minerconf":
		return handleMinerConfResult(msg)
	case "rootfs", "bit":
		return handleUpgradeResult(msg)
	case "scan":
		return handleScanResultMsg(msg)
	case "shutdown":
		return handleShutdownResult(msg)
	case "start":
		return handleStartResult(msg)
	case "debug":
		NotifyDebugResult(msg)
		return nil
	case "reboot", "reset", "kill_cgminer", "clear_refine", "sync_time",
		"led", "change_password", "backup", "upload_conf",
		"network_diag", "set_silent_reboot", "set_no_network",
		"monitor", "kernel_log", "log_file_list", "network_conf":
		return handleGenericResult(msg)
	default:
		logger.Warn("unknown agent result category", zap.String("category", msg.Category))
	}

	return nil
}

// handleAgentStatusReportMsg processes batch miner status reports from the agent
func handleAgentStatusReportMsg(body []byte) error {
	var msg struct {
		Reports []AgentMinerStatusReport `json:"reports"`
	}
	if err := json.Unmarshal(body, &msg); err != nil {
		logger.Error("invalid agent_status_report message", zap.Error(err))
		return nil
	}

	logger.Info("agent status report received", zap.Int("count", len(msg.Reports)))

	var errCount int
	for _, r := range msg.Reports {
		logger.Info("processing status report",
			zap.String("ip", r.IP),
			zap.String("mac", r.MAC),
			zap.String("miner_type", r.MinerType),
			zap.String("ghs5s", r.GHs5s),
			zap.String("ghsav", r.GHsAv),
			zap.String("running_mode", r.RunningMode),
			zap.String("farm_code", r.FarmCode),
			zap.String("agent_id", r.AgentID),
		)
		req := statusReportToRequest(r)
		if err := ReportMinerStatus(&req); err != nil {
			logger.Warn("process status report failed",
				zap.String("ip", r.IP),
				zap.Error(err),
			)
			errCount++
		}
	}

	if errCount > 0 {
		logger.Warn("status report partial failures",
			zap.Int("total", len(msg.Reports)),
			zap.Int("failed", errCount),
		)
	}

	return nil
}

// handleAgentScanResultMsg processes scan result reports from the agent
func handleAgentScanResultMsg(body []byte) error {
	var msg struct {
		Reports []AgentScanResultReport `json:"reports"`
	}
	if err := json.Unmarshal(body, &msg); err != nil {
		logger.Error("invalid agent_scan_result message", zap.Error(err))
		return nil
	}

	logger.Info("agent scan result received", zap.Int("count", len(msg.Reports)))

	completedTasks := make(map[int64]bool)

	for _, r := range msg.Reports {
		_ = CreateScanResult(&ScanResult{
			ScanTaskID: r.ScanTaskID,
			IP:         r.IP,
			MAC:        r.MAC,
			Brand:      r.Brand,
			MinerType:  r.MinerType,
			Hostname:   r.Hostname,
			Status:     r.Status,
			ErrorMsg:   r.ErrorMsg,
		})

		if r.ScanTaskID > 0 {
			completedTasks[r.ScanTaskID] = true
		}

		if r.Status == "found" && r.MAC != "" {
			f, _ := GetFarmByCode(r.FarmCode)
			farmID := int64(0)
			if f != nil {
				farmID = f.ID
			}

			existing, _ := GetMinerResourceByMAC(r.MAC)
			if existing == nil && r.IP != "" {
				existing, _ = GetMinerResourceByIP(r.IP)
			}

			if existing != nil {
				existing.IP = r.IP
				existing.MinerType = r.MinerType
				existing.Hostname = r.Hostname
				existing.FirmwareVersion = r.Version
				if r.Brand != "" {
					existing.Brand = r.Brand
				}
				syncCodeFromHostname(existing)
				_ = UpdateMinerResource(existing)
			} else if farmID > 0 {
				newMiner := &MinerResource{
					FarmID:          farmID,
					IP:              r.IP,
					MAC:             r.MAC,
					Brand:           r.Brand,
					MinerType:       r.MinerType,
					Hostname:        r.Hostname,
					FirmwareVersion: r.Version,
					Status:          string(MinerResourceUnbound),
				}
				syncCodeFromHostname(newMiner)
				_ = CreateMinerResource(newMiner)
			}
		}
	}

	for taskID := range completedTasks {
		task, _ := GetScanTaskByID(taskID)
		if task != nil && task.Status == "running" {
			task.Status = "completed"
			_ = UpdateScanTask(task)
			logger.Info("scan task completed", zap.Int64("task_id", taskID))
		}
	}

	return nil
}

func statusReportToRequest(r AgentMinerStatusReport) ReportStatusRequest {
	ghs5s, _ := strconv.ParseFloat(r.GHs5s, 64)
	ghsav, _ := strconv.ParseFloat(r.GHsAv, 64)
	accepted, _ := strconv.ParseInt(r.Accepted, 10, 64)
	rejected, _ := strconv.ParseInt(r.Rejected, 10, 64)
	hw, _ := strconv.ParseInt(r.HW, 10, 64)

	return ReportStatusRequest{
		FarmCode:        r.FarmCode,
		IP:              r.IP,
		MAC:             r.MAC,
		Brand:           r.Brand,
		MinerType:       r.MinerType,
		Hostname:        r.Hostname,
		GHs5s:           ghs5s,
		GHsAv:           ghsav,
		Accepted:        accepted,
		Rejected:        rejected,
		HW:              hw,
		Elapsed:         parseElapsedSeconds(r.Elapsed),
		ErrorCode:       r.ErrorCode,
		Power:           r.Power,
		Voltage:         r.Voltage,
		Current:         r.Current,
		RunningMode:     r.RunningMode,
		CoinType:        r.CoinType,
		Freq:            r.Freq,
		FirmwareVersion: r.FirmwareVersion,
		ChainInfo:       r.ChainInfo,
		FanInfo:         r.FanInfo,
		PoolInfo:        r.PoolInfo,
		NetworkConf:     r.NetworkConf,
		MinerConf:       r.MinerConf,
	}
}

func handleMinerConfResult(msg AgentResultMessage) error {
	miner, _ := GetMinerResourceByIP(msg.IP)
	if miner == nil {
		logger.Warn("miner not found for conf result", zap.String("ip", msg.IP))
		return nil
	}

	if !msg.Success {
		logger.Error("miner conf push failed",
			zap.String("ip", msg.IP),
			zap.Int("error_code", msg.ErrorCode),
			zap.String("error_msg", msg.ErrorMsg),
		)
		miner.ErrorCode = msg.ErrorCode
		_ = UpdateMinerResource(miner)
	} else {
		logger.Info("miner conf push succeeded", zap.String("ip", msg.IP))
	}
	return nil
}

func handleUpgradeResult(msg AgentResultMessage) error {
	miner, _ := GetMinerResourceByIP(msg.IP)
	if !msg.Success {
		logger.Error("firmware upgrade failed",
			zap.String("category", msg.Category),
			zap.String("ip", msg.IP),
			zap.Int("error_code", msg.ErrorCode),
		)
		if miner != nil {
			miner.ErrorCode = msg.ErrorCode
			_ = UpdateMinerResource(miner)
		}
	} else {
		logger.Info("firmware upgrade completed",
			zap.String("category", msg.Category),
			zap.String("ip", msg.IP),
		)
		if miner != nil {
			miner.Status = string(MinerResourceBound)
			_ = UpdateMinerResource(miner)
		}
	}
	return nil
}

func handleScanResultMsg(msg AgentResultMessage) error {
	logger.Info("scan result received",
		zap.String("ip", msg.IP),
		zap.Bool("success", msg.Success),
	)
	return nil
}

func handleShutdownResult(msg AgentResultMessage) error {
	miner, _ := GetMinerResourceByIP(msg.IP)
	if miner != nil {
		if msg.Success {
			miner.Status = string(MinerResourceMaintain)
		}
		_ = UpdateMinerResource(miner)
	}
	return nil
}

func handleStartResult(msg AgentResultMessage) error {
	miner, _ := GetMinerResourceByIP(msg.IP)
	if miner != nil && msg.Success {
		miner.Status = string(MinerResourceBound)
		_ = UpdateMinerResource(miner)
	}
	return nil
}

func handleGenericResult(msg AgentResultMessage) error {
	level := "info"
	if !msg.Success {
		level = "error"
	}
	logger.Info("control result",
		zap.String("level", level),
		zap.String("category", msg.Category),
		zap.String("ip", msg.IP),
		zap.Bool("success", msg.Success),
		zap.String("error_msg", msg.ErrorMsg),
	)
	return nil
}

// ===== Agent Heartbeat =====

type AgentHeartbeatMessage struct {
	AgentID        string   `json:"agent_id"`
	FarmCodes      []string `json:"farm_codes"`
	Version        string   `json:"version"`
	Hostname       string   `json:"hostname"`
	IP             string   `json:"ip"`
	OS             string   `json:"os"`
	MaxConcurrency int      `json:"max_concurrency"`
	Uptime         int64    `json:"uptime"`
}

func handleAgentHeartbeatMsg(body []byte) error {
	var msg AgentHeartbeatMessage
	if err := json.Unmarshal(body, &msg); err != nil {
		logger.Error("invalid agent_heartbeat message", zap.Error(err))
		return nil
	}

	logger.Debug("heartbeat received", zap.String("agent_id", msg.AgentID))

	now := time.Now()
	existing, _ := GetAgentByAgentID(msg.AgentID)
	if existing == nil {
		logger.Warn("heartbeat from unknown agent, ignoring (must register via admin first)",
			zap.String("agent_id", msg.AgentID))
		return nil
	}

	existing.Status = string(AgentStatusOnline)
	existing.Version = msg.Version
	existing.Hostname = msg.Hostname
	existing.IP = msg.IP
	existing.OS = msg.OS
	existing.FarmCodes = strings.Join(msg.FarmCodes, ",")
	existing.MaxConcurrency = msg.MaxConcurrency
	existing.LastHeartbeat = &now
	if err := UpdateAgent(existing); err != nil {
		logger.Error("update agent heartbeat failed", zap.Error(err))
		return nil
	}

	// Sync Farm.AgentID for the agent's authorized farms
	authorizedFarms, _ := GetAgentFarms(existing.ID)
	authorizedCodes := make(map[string]bool)
	for _, f := range authorizedFarms {
		authorizedCodes[f.Code] = true
		if f.AgentID != existing.AgentID {
			f.AgentID = existing.AgentID
			_ = UpdateFarm(f)
		}
	}

	for _, code := range msg.FarmCodes {
		if !authorizedCodes[code] {
			logger.Warn("agent reports unauthorized farm_code, skipping",
				zap.String("agent_id", msg.AgentID),
				zap.String("farm_code", code))
		}
	}

	return nil
}

// ===== Agent Upgrade Result =====

type AgentUpgradeResultMessage struct {
	AgentID string `json:"agent_id"`
	Version string `json:"version"`
	Status  string `json:"status"`
	Error   string `json:"error"`
}

func handleAgentUpgradeResultMsg(body []byte) error {
	var msg AgentUpgradeResultMessage
	if err := json.Unmarshal(body, &msg); err != nil {
		logger.Error("invalid agent_upgrade_result message", zap.Error(err))
		return nil
	}

	logger.Info("agent upgrade result received",
		zap.String("agent_id", msg.AgentID),
		zap.String("version", msg.Version),
		zap.String("status", msg.Status))

	tasks, err := GetPendingUpgradeTasksForAgent(msg.AgentID)
	if err != nil {
		return nil
	}

	// Also check "sending" status tasks
	sendingTasks, _ := getUpgradeTasksByStatus(msg.AgentID, string(UpgradeStatusSending))
	tasks = append(tasks, sendingTasks...)

	now := time.Now()
	for _, t := range tasks {
		if t.TargetVersion == msg.Version {
			if msg.Status == "success" {
				t.Status = string(UpgradeStatusSuccess)
			} else {
				t.Status = string(UpgradeStatusFailed)
				t.ErrorMsg = msg.Error
			}
			t.UpdatedAt = now
			_ = UpdateAgentUpgradeTask(t)
			break
		}
	}

	return nil
}

func getUpgradeTasksByStatus(agentID, status string) ([]*AgentUpgradeTask, error) {
	var tasks []*AgentUpgradeTask
	return tasks, db.Engine().Where("agent_id = ? AND status = ?", agentID, status).Find(&tasks)
}
