package reporter

import (
	"fmt"

	"volcminer-agent/config"
	"volcminer-agent/utils"

	"go.uber.org/zap"
)

var (
	queueAgentResult       = "agent_result"
	queueAgentStatusReport = "agent_status_report"
	queueAgentScanResult   = "agent_scan_result"
)

type TaskResult struct {
	AgentID   string      `json:"agent_id"`
	FarmCode  string      `json:"farm_code"`
	Category  string      `json:"category"`
	IP        string      `json:"ip"`
	MAC       string      `json:"mac"`
	Success   bool        `json:"success"`
	ErrorCode int         `json:"error_code"`
	ErrorMsg  string      `json:"error_msg"`
	Data      interface{} `json:"data,omitempty"`
}

type MinerStatusReport struct {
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

type ScanResultReport struct {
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

type BatchStatusMessage struct {
	AgentID string              `json:"agent_id"`
	Reports []MinerStatusReport `json:"reports"`
}

type BatchScanMessage struct {
	AgentID string             `json:"agent_id"`
	Reports []ScanResultReport `json:"reports"`
}

func Init() error {
	cfg := config.Get()
	if cfg.ReportQueues.AgentResult != "" {
		queueAgentResult = cfg.ReportQueues.AgentResult
	}
	if cfg.ReportQueues.AgentStatusReport != "" {
		queueAgentStatusReport = cfg.ReportQueues.AgentStatusReport
	}
	if cfg.ReportQueues.AgentScanResult != "" {
		queueAgentScanResult = cfg.ReportQueues.AgentScanResult
	}

	queues := []string{queueAgentResult, queueAgentStatusReport, queueAgentScanResult}
	for _, q := range queues {
		if _, err := utils.DeclareQueue(q); err != nil {
			return fmt.Errorf("declare reporter queue %s: %w", q, err)
		}
	}
	return nil
}

func ReportTaskResult(result TaskResult) error {
	result.AgentID = config.Get().AgentID
	if err := utils.Publish(queueAgentResult, result); err != nil {
		config.Logger.Error("publish task result to MQ failed", zap.Error(err))
		return fmt.Errorf("publish task result: %w", err)
	}
	return nil
}

func ReportMinerStatuses(reports []MinerStatusReport) error {
	agentID := config.Get().AgentID
	for i := range reports {
		reports[i].AgentID = agentID
	}
	msg := BatchStatusMessage{AgentID: agentID, Reports: reports}
	if err := utils.Publish(queueAgentStatusReport, msg); err != nil {
		config.Logger.Error("publish miner statuses to MQ failed", zap.Error(err))
		return fmt.Errorf("publish miner statuses: %w", err)
	}
	return nil
}

func ReportScanResults(reports []ScanResultReport) error {
	agentID := config.Get().AgentID
	for i := range reports {
		reports[i].AgentID = agentID
	}
	msg := BatchScanMessage{AgentID: agentID, Reports: reports}
	if err := utils.Publish(queueAgentScanResult, msg); err != nil {
		config.Logger.Error("publish scan results to MQ failed", zap.Error(err))
		return fmt.Errorf("publish scan results: %w", err)
	}
	return nil
}
