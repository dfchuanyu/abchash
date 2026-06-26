package farm

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"cloud-platform/backend/internal/shared/config"
	"cloud-platform/backend/internal/shared/logger"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// RegisterAppRoutes registers routes called by CloudMiner (app token auth)
func RegisterAppRoutes(rg *gin.RouterGroup) {
	res := rg.Group("/miner_resources")
	{
		res.POST("/distribute", handleDistribute)
		res.POST("/re_distribute", handleReDistribute)
		res.POST("/set_strategy", handleSetStrategy)
		res.POST("/miner_status", handleGetMinerStatus)
		res.POST("/transfer_miner", handleTransferMiner)
		res.POST("/cloud_hashrate", handleCloudHashrate)
		res.POST("/shutdown", handleShutdownMiner)
		res.POST("/start", handleStartMiner)
		res.POST("/reboot", handleRebootMiner)
		res.POST("/set_network", handleSetNetworkMiner)
	}
}

// RegisterAgentRoutes registers routes called by Farm Agents (Agent Token auth)
func RegisterAgentRoutes(rg *gin.RouterGroup) {
	rg.POST("/agent/register", handleAgentRegister)
	rg.GET("/agent/ws", handleAgentWebSocket)
	rg.POST("/agent/heartbeat", handleAgentHTTPHeartbeat)
	rg.POST("/agent/logs", handleAgentLogs)
	rg.POST("/miner_resources", handleAgentRegisterMiner)
	rg.POST("/miner_resources/update_conf", handleAgentUpdateConf)
	rg.POST("/miner_statuses", handleAgentReportStatus)
}

// RegisterAdminRoutes registers farm management routes (JWT auth)
func RegisterAdminRoutes(rg *gin.RouterGroup) {
	// Miner Brands
	brands := rg.Group("/brands")
	{
		brands.GET("", handleListMinerBrands)
		brands.GET("/:id", handleGetMinerBrand)
		brands.POST("", handleCreateMinerBrand)
		brands.PUT("/:id", handleUpdateMinerBrand)
		brands.DELETE("/:id", handleDeleteMinerBrand)
	}
	// Farms
	farms := rg.Group("/farms")
	{
		farms.GET("", handleListFarms)
		farms.GET("/:id", handleGetFarm)
		farms.POST("", handleCreateFarm)
		farms.PUT("/:id", handleUpdateFarm)
		farms.DELETE("/:id", handleDeleteFarm)
	}
	// IP Ranges
	ipRanges := rg.Group("/ip_ranges")
	{
		ipRanges.GET("", handleListIpRanges)
		ipRanges.POST("", handleCreateIpRange)
		ipRanges.DELETE("/:id", handleDeleteIpRange)
	}
	// Miner Resources
	miners := rg.Group("/miners")
	{
		miners.GET("", handleListMinerResources)
		miners.GET("/:id", handleGetMinerResource)
		miners.DELETE("/:id", handleDeleteMinerResource)
		miners.GET("/:id/statuses", handleGetMinerStatusHistory)
		miners.GET("/:id/hashrate_curve", handleMinerHashrateCurve)
		miners.GET("/:id/events", handleGetMinerEvents)
		miners.POST("/:id/upgrade", handleUpgradeMiner)
		miners.POST("/:id/poll", handlePollMinerStatus)
		// VolcMiner 扩展操作
		miners.POST("/:id/reboot", handleMinerControl("reboot"))
		miners.POST("/:id/reset", handleMinerControl("reset"))
		miners.POST("/:id/kill_cgminer", handleMinerControl("kill_cgminer"))
		miners.POST("/:id/clear_refine", handleMinerControl("clear_refine"))
		miners.POST("/:id/sync_time", handleMinerControl("sync_time"))
		miners.POST("/:id/backup", handleMinerControl("backup"))
		miners.POST("/:id/led", handleMinerLED)
		miners.POST("/:id/set_network", handleMinerSetNetwork)
		miners.POST("/:id/change_password", handleMinerChangePassword)
		miners.POST("/:id/upload_conf", handleMinerControl("upload_conf"))
		miners.POST("/:id/network_diag", handleMinerNetworkDiag)
		miners.POST("/:id/set_silent_reboot", handleMinerSetMode("set_silent_reboot", "mode"))
		miners.POST("/:id/set_no_network", handleMinerSetMode("set_no_network", "mode"))
		miners.GET("/:id/monitor", handleMinerMonitor)
		miners.GET("/:id/logs", handleMinerLogList)
		miners.GET("/:id/logs/:filename", handleMinerLogContent)
		// Debug
		miners.POST("/:id/debug", handleMinerDebug)
		miners.POST("/debug", handleMinerDebugDirect)
		// Batch operations
		miners.POST("/batch_reboot", handleBatchControl("reboot"))
		miners.POST("/batch_config", handleBatchConfig)
		miners.POST("/batch_upgrade", handleBatchUpgrade)
	}
	// Agents
	agents := rg.Group("/agents")
	{
		agents.GET("", handleListAgents)
		agents.GET("/:id", handleGetAgent)
		agents.GET("/:id/logs", handleListAgentLogs)
		agents.POST("", handleCreateAgentAdmin)
		agents.PUT("/:id", handleUpdateAgentAdmin)
		agents.DELETE("/:id", handleDeleteAgentAdmin)
		agents.POST("/:id/regenerate_token", handleRegenerateAgentToken)
		agents.GET("/:id/farms", handleGetAgentFarmsAdmin)
		agents.POST("/:id/upgrade", handleUpgradeAgent)
		agents.GET("/:id/upgrade_tasks", handleListAgentUpgradeTasks)
	}
	// Agent Versions
	agentVersions := rg.Group("/agent-versions")
	{
		agentVersions.GET("", handleListAgentVersions)
		agentVersions.POST("/upload", handleUploadAgentVersion)
		agentVersions.PUT("/:id", handleUpdateAgentVersion)
		agentVersions.DELETE("/:id", handleDeleteAgentVersion)
	}
	// Alerts
	RegisterAlertRoutes(rg)
	// Groups / Tags / Racks
	RegisterGroupRoutes(rg)
	// Advanced Management
	RegisterAdvancedRoutes(rg)
	// Firmware
	firmware := rg.Group("/firmware")
	{
		firmware.GET("/bits", handleListMinerBits)
		firmware.POST("/bits", handleCreateMinerBit)
		firmware.GET("/rootfs", handleListRootfs)
		firmware.POST("/rootfs", handleCreateRootfs)
	}
	// Scan
	rg.POST("/farms/:id/scan", handleScanFarm)
	rg.GET("/scan_tasks", handleListScanTasks)
	rg.GET("/scan_tasks/:id", handleGetScanTask)
	// Batch shutdown/start
	miners.POST("/batch_shutdown", handleBatchShutdown)
	miners.POST("/batch_start", handleBatchStart)
	// Temperature
	rg.GET("/temperature", handleTemperatureOverview)
	// Dashboard
	rg.GET("/dashboard", handleDashboard)
	rg.GET("/dashboard/workers", handleDashboardWorkers)
}

// ===== MinerBrand Admin handlers =====

func handleListMinerBrands(c *gin.Context) {
	status := c.Query("status")
	brands, err := GetAllMinerBrands(status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": brands})
}

func handleGetMinerBrand(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	b, err := GetMinerBrandByID(id)
	if err != nil || b == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "brand not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": b})
}

func handleCreateMinerBrand(c *gin.Context) {
	var b MinerBrand
	if err := c.ShouldBindJSON(&b); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if b.Status == "" {
		b.Status = string(MinerBrandActive)
	}
	existing, _ := GetMinerBrandByCode(b.Code)
	if existing != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "brand code already exists"})
		return
	}
	if err := CreateMinerBrand(&b); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": b})
}

func handleUpdateMinerBrand(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	existing, err := GetMinerBrandByID(id)
	if err != nil || existing == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "brand not found"})
		return
	}
	if err := c.ShouldBindJSON(existing); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	existing.ID = id
	if err := UpdateMinerBrand(existing); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": existing})
}

func handleDeleteMinerBrand(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	b, err := GetMinerBrandByID(id)
	if err != nil || b == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "brand not found"})
		return
	}
	count, _ := CountMinerResourcesByBrand(b.Code)
	if count > 0 {
		c.JSON(http.StatusConflict, gin.H{"error": fmt.Sprintf("brand is in use by %d miners", count)})
		return
	}
	if err := DeleteMinerBrand(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

// ===== App Token handlers (called by CloudMiner) =====

func handleDistribute(c *gin.Context) {
	var req DistributeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 2400, "message": err.Error()})
		return
	}
	resp, err := DistributeMiner(&req)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 2404, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 2000, "message": "Success", "data": resp})
}

func handleReDistribute(c *gin.Context) {
	var req DistributeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 2400, "message": err.Error()})
		return
	}
	resp, err := ReDistributeMiner(&req)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 2404, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 2000, "message": "Success", "data": resp})
}

func handleSetStrategy(c *gin.Context) {
	var req SetStrategyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 2400, "message": err.Error()})
		return
	}
	if err := SetMinerStrategy(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 2500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 2000, "message": "下发成功"})
}

func handleGetMinerStatus(c *gin.Context) {
	var req struct {
		No string `json:"no"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 2400, "message": err.Error()})
		return
	}
	miner, err := GetMinerCurrentStatus(req.No)
	if err != nil || miner == nil {
		c.JSON(http.StatusOK, gin.H{"code": 2404, "message": "not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 2000, "data": miner})
}

func handleTransferMiner(c *gin.Context) {
	var req struct {
		FromNo string `json:"from_no"`
		No     string `json:"no"`
		Email  string `json:"email"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 2400, "message": err.Error()})
		return
	}

	miner, err := GetMinerResourceByNo(req.FromNo)
	if err != nil || miner == nil {
		c.JSON(http.StatusOK, gin.H{"code": 2404, "message": "miner not found"})
		return
	}

	miner.No = req.No
	miner.Email = req.Email
	miner.ContractNo = req.No
	if err := UpdateMinerResource(miner); err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 2500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 2000, "message": "Success"})
}

func handleCloudHashrate(c *gin.Context) {
	var req struct {
		No    string `json:"no"`
		Hours int    `json:"hours"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 2400, "message": err.Error()})
		return
	}
	miner, err := GetMinerCurrentStatus(req.No)
	if err != nil || miner == nil {
		c.JSON(http.StatusOK, gin.H{"code": 2404, "message": "not found"})
		return
	}

	if req.Hours > 0 {
		points, err := GetHashrateCurve(miner.ID, req.Hours)
		if err != nil {
			c.JSON(http.StatusOK, gin.H{"code": 2500, "message": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"code": 2000, "data": points})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 2000,
		"data": gin.H{
			"ghs5s":   miner.GHs5s,
			"ghsav":   miner.GHsAv,
			"elapsed": miner.Elapsed,
		},
	})
}

func handleRebootMiner(c *gin.Context) {
	var req struct {
		No string `json:"no" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 4000, "message": err.Error()})
		return
	}
	miner, err := GetMinerResourceByNo(req.No)
	if err != nil || miner == nil {
		c.JSON(http.StatusOK, gin.H{"code": 2404, "message": "miner not found"})
		return
	}
	if err := ControlMiner(miner.ID, "reboot", nil); err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 2500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 2000, "message": "reboot command sent"})
}

func handleSetNetworkMiner(c *gin.Context) {
	var req struct {
		No   string            `json:"no" binding:"required"`
		Conf map[string]string `json:"conf" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 4000, "message": err.Error()})
		return
	}
	miner, err := GetMinerResourceByNo(req.No)
	if err != nil || miner == nil {
		c.JSON(http.StatusOK, gin.H{"code": 2404, "message": "miner not found"})
		return
	}
	if err := SetMinerNetwork(miner.ID, req.Conf); err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 2500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 2000, "message": "network config sent"})
}

// ===== Agent Registration & Heartbeat =====

// handleAgentRegister is called by the agent on startup.
// Returns the agent config: associated farms, RabbitMQ connection, miner credentials.
func handleAgentRegister(c *gin.Context) {
	agent, exists := c.Get("agent")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "agent not identified"})
		return
	}
	ag := agent.(*Agent)

	farms, _ := GetAgentFarms(ag.ID)

	type farmInfo struct {
		Code     string `json:"code"`
		Name     string `json:"name"`
		Username string `json:"username"`
		Password string `json:"password"`
	}
	var farmList []farmInfo
	var farmCodes []string
	for _, f := range farms {
		farmList = append(farmList, farmInfo{
			Code:     f.Code,
			Name:     f.Name,
			Username: f.Username,
			Password: f.Password,
		})
		farmCodes = append(farmCodes, f.Code)
	}

	cfg, _ := config.Load()
	mqInfo := map[string]interface{}{
		"host":     cfg.RabbitMQ.Host,
		"port":     cfg.RabbitMQ.Port,
		"username": cfg.RabbitMQ.Username,
		"password": cfg.RabbitMQ.Password,
		"vhost":    cfg.RabbitMQ.VHost,
	}

	// Queue names for each farm (agent consumes these)
	type queueMap struct {
		MinerUpgrade string `json:"miner_upgrade"`
		MinerStatus  string `json:"miner_status"`
		ScanMiners   string `json:"scan_miners"`
		MinerControl string `json:"miner_control"`
		MinerNetwork string `json:"miner_network"`
	}
	queues := make(map[string]queueMap)
	for _, code := range farmCodes {
		queues[code] = queueMap{
			MinerUpgrade: FarmQueue(QueueMinerUpgrade, code),
			MinerStatus:  FarmQueue(QueueMinerStatus, code),
			ScanMiners:   FarmQueue(QueueScanMiners, code),
			MinerControl: FarmQueue(QueueMinerControl, code),
			MinerNetwork: FarmQueue(QueueMinerNetwork, code),
		}
	}

	scheme := "wss"
	if c.Request.TLS == nil && c.GetHeader("X-Forwarded-Proto") != "https" {
		scheme = "ws"
	}
	wsURL := fmt.Sprintf("%s://%s/api/v1/agent/ws", scheme, c.Request.Host)

	c.JSON(http.StatusOK, gin.H{
		"agent_id":   ag.AgentID,
		"farms":      farmList,
		"farm_codes": farmCodes,
		"rabbitmq":   mqInfo,
		"queues":     queues,
		"report_queues": map[string]string{
			"agent_result":        QueueAgentResult,
			"agent_status_report": QueueAgentStatusReport,
			"agent_scan_result":   QueueAgentScanResult,
			"agent_heartbeat":     QueueAgentHeartbeat,
		},
		"ws_url": wsURL,
	})
}

// handleAgentHTTPHeartbeat processes heartbeat via HTTP (alternative to RabbitMQ heartbeat)
func handleAgentHTTPHeartbeat(c *gin.Context) {
	ag, exists := c.Get("agent")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "agent not identified"})
		return
	}
	agent := ag.(*Agent)

	var req struct {
		Version        string `json:"version"`
		Hostname       string `json:"hostname"`
		IP             string `json:"ip"`
		OS             string `json:"os"`
		MaxConcurrency int    `json:"max_concurrency"`
		Uptime         int64  `json:"uptime"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	now := time.Now()
	agent.Status = string(AgentStatusOnline)
	agent.Version = req.Version
	agent.Hostname = req.Hostname
	agent.IP = req.IP
	agent.OS = req.OS
	if req.MaxConcurrency > 0 {
		agent.MaxConcurrency = req.MaxConcurrency
	}
	agent.LastHeartbeat = &now
	_ = UpdateAgent(agent)

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// handleAgentLogs receives batched agent logs.
func handleAgentLogs(c *gin.Context) {
	agent, exists := c.Get("agent")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "agent not identified"})
		return
	}
	ag := agent.(*Agent)

	type logItem struct {
		Level   string `json:"level"`
		Message string `json:"message"`
		Time    int64  `json:"time"`
	}
	var req struct {
		Logs []logItem `json:"logs"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if len(req.Logs) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "logs empty"})
		return
	}
	if len(req.Logs) > 500 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "too many logs"})
		return
	}

	now := time.Now()
	logs := make([]*AgentLog, 0, len(req.Logs))
	for _, item := range req.Logs {
		msg := strings.TrimSpace(item.Message)
		if msg == "" {
			continue
		}
		if len(msg) > 2048 {
			msg = msg[:2048]
		}
		created := now
		if item.Time > 0 {
			created = parseAgentLogTime(item.Time)
		}
		logs = append(logs, &AgentLog{
			AgentID:   ag.AgentID,
			Level:     item.Level,
			Message:   msg,
			CreatedAt: created,
		})
	}

	if len(logs) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no valid logs"})
		return
	}
	if err := CreateAgentLogs(logs); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "save logs failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"inserted": len(logs)})
}

func parseAgentLogTime(ts int64) time.Time {
	if ts > 1_000_000_000_000 {
		return time.UnixMilli(ts)
	}
	return time.Unix(ts, 0)
}

// ===== Agent handlers (called by Farm Agent) =====

func handleAgentRegisterMiner(c *gin.Context) {
	var req struct {
		IP              string `json:"ip"`
		MAC             string `json:"mac"`
		Code            string `json:"code"`
		FarmCode        string `json:"farm_code"`
		MinerType       string `json:"miner_type"`
		Hostname        string `json:"hostname"`
		FirmwareVersion string `json:"firmware_version"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	f, _ := GetFarmByCode(req.FarmCode)
	if f == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "farm not found"})
		return
	}

	// Check if miner already exists by MAC or IP
	existing, _ := GetMinerResourceByMAC(req.MAC)
	if existing == nil && req.IP != "" {
		existing, _ = GetMinerResourceByIP(req.IP)
	}

	if existing != nil {
		existing.IP = req.IP
		existing.MAC = req.MAC
		if req.MinerType != "" {
			existing.MinerType = req.MinerType
		}
		if req.Hostname != "" {
			existing.Hostname = req.Hostname
		}
		if req.FirmwareVersion != "" {
			existing.FirmwareVersion = req.FirmwareVersion
		}
		_ = UpdateMinerResource(existing)
		c.JSON(http.StatusOK, gin.H{"code": 2000, "data": existing})
		return
	}

	m := &MinerResource{
		FarmID:          f.ID,
		Code:            req.Code,
		IP:              req.IP,
		MAC:             req.MAC,
		MinerType:       req.MinerType,
		Hostname:        req.Hostname,
		FirmwareVersion: req.FirmwareVersion,
		Status:          string(MinerResourceUnbound),
	}
	if err := CreateMinerResource(m); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 2000, "data": m})
}

func handleAgentUpdateConf(c *gin.Context) {
	var req struct {
		No        string `json:"no"`
		IP        string `json:"ip"`
		MAC       string `json:"mac"`
		MinerConf string `json:"miner_conf"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	m, _ := GetMinerResourceByNo(req.No)
	if m == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "miner not found"})
		return
	}

	if req.MinerConf != "" {
		m.MinerConf = req.MinerConf
	}
	if req.IP != "" {
		m.IP = req.IP
	}
	_ = UpdateMinerResource(m)
	c.JSON(http.StatusOK, gin.H{"code": 2000, "message": "updated"})
}

func handleAgentReportStatus(c *gin.Context) {
	// Use raw map to accept elapsed as string (firmware sends duration format)
	var raw map[string]interface{}
	if err := c.ShouldBindJSON(&raw); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	req := ReportStatusRequest{
		No:     getStringField(raw, "no"),
		IP:     getStringField(raw, "ip"),
		MAC:    getStringField(raw, "mac"),
		FarmCode: getStringField(raw, "farm_code"),
		Brand:  getStringField(raw, "brand"),
		MinerType: getStringField(raw, "miner_type"),
		Hostname: getStringField(raw, "hostname"),
		Elapsed: parseElapsedSeconds(getStringField(raw, "elapsed")),
		GHs5s:  getFloatField(raw, "ghs5s"),
		GHsAv:  getFloatField(raw, "ghsav"),
		Accepted: getIntField(raw, "accepted"),
		Rejected: getIntField(raw, "rejected"),
		HW:     getIntField(raw, "hw"),
		PoolIndex: int(getIntField(raw, "pool_index")),
		MinerConf: getStringField(raw, "miner_conf"),
		ErrorCode: int(getIntField(raw, "error_code")),
		Power:  getStringField(raw, "power"),
		Voltage: getStringField(raw, "voltage"),
		Current: getStringField(raw, "current"),
		RunningMode: getStringField(raw, "running_mode"),
		ChainInfo: getStringField(raw, "chain_info"),
		FanInfo: getStringField(raw, "fan_info"),
		PoolInfo: getStringField(raw, "pool_info"),
	}

	// If no No is provided, try to find miner by IP
	if req.No == "" && req.IP != "" {
		miner, _ := GetMinerResourceByIP(req.IP)
		if miner != nil {
			req.No = miner.No
		}
	}

	if err := ReportMinerStatus(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 2000, "message": "reported"})
}

func getStringField(raw map[string]interface{}, key string) string {
	if v, ok := raw[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

func getFloatField(raw map[string]interface{}, key string) float64 {
	if v, ok := raw[key]; ok {
		switch val := v.(type) {
		case float64:
			return val
		case string:
			f, _ := strconv.ParseFloat(val, 64)
			return f
		case json.Number:
			f, _ := val.Float64()
			return f
		}
	}
	return 0
}

func getIntField(raw map[string]interface{}, key string) int64 {
	if v, ok := raw[key]; ok {
		switch val := v.(type) {
		case float64:
			return int64(val)
		case string:
			n, _ := strconv.ParseInt(val, 10, 64)
			return n
		case json.Number:
			n, _ := val.Int64()
			return n
		}
	}
	return 0
}

// ===== Farm Admin handlers =====

func handleListFarms(c *gin.Context) {
	status := c.Query("status")
	farms, err := GetAllFarms(status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": farms})
}

func handleGetFarm(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	f, err := GetFarmByID(id)
	if err != nil || f == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "farm not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": f})
}

func handleCreateFarm(c *gin.Context) {
	var f Farm
	if err := c.ShouldBindJSON(&f); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if f.Status == "" {
		f.Status = string(FarmStatusRunning)
	}
	if err := CreateFarm(&f); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": f})
}

func handleUpdateFarm(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	existing, err := GetFarmByID(id)
	if err != nil || existing == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "farm not found"})
		return
	}

	// 先读 raw body 一份，用来挑出密码字段（model 上 password 字段是 json:"-"，
	// ShouldBindJSON 不会写入；保留 json:"-" 是为了 GET 时不暴露明文密码）
	raw, _ := io.ReadAll(c.Request.Body)
	c.Request.Body = io.NopCloser(bytes.NewBuffer(raw)) // 还回去给 ShouldBindJSON 用

	if err := c.ShouldBindJSON(existing); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 单独提取密码字段：空字符串表示"不修改"（前端只在用户输入新密码时才发该字段）
	var passwords struct {
		Password        *string `json:"password"`
		DefaultPoolPass *string `json:"default_pool_pass"`
	}
	if err := json.Unmarshal(raw, &passwords); err == nil {
		if passwords.Password != nil && *passwords.Password != "" {
			existing.Password = *passwords.Password
		}
		if passwords.DefaultPoolPass != nil && *passwords.DefaultPoolPass != "" {
			existing.DefaultPoolPass = *passwords.DefaultPoolPass
		}
	}

	existing.ID = id
	if err := UpdateFarm(existing); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": existing})
}

func handleDeleteFarm(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	existing, err := GetFarmByID(id)
	if err != nil || existing == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "farm not found"})
		return
	}
	if err := SoftDeleteFarm(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "farm deleted"})
}

func handleListIpRanges(c *gin.Context) {
	farmID, _ := strconv.ParseInt(c.Query("farm_id"), 10, 64)
	ranges, err := GetIpRangesByFarmID(farmID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": ranges})
}

func handleCreateIpRange(c *gin.Context) {
	var r IpRange
	if err := c.ShouldBindJSON(&r); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := CreateIpRange(&r); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": r})
}

func handleDeleteIpRange(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := DeleteIpRange(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func handleListMinerResources(c *gin.Context) {
	farmID, _ := strconv.ParseInt(c.Query("farm_id"), 10, 64)
	status := c.Query("status")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "50"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 200 {
		pageSize = 50
	}

	miners, total, err := GetMinerResources(farmID, status, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": miners, "total": total, "page": page, "page_size": pageSize})
}

func handleGetMinerResource(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	m, err := GetMinerResourceByID(id)
	if err != nil || m == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "miner not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": m})
}

func handleDeleteMinerResource(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	m, err := GetMinerResourceByID(id)
	if err != nil || m == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "miner not found"})
		return
	}

	// Safety guard: only allow deleting unbound/unassigned miners.
	if m.Status != string(MinerResourceUnbound) || m.No != "" || m.ContractNo != "" || m.Email != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "only unbound and unassigned miners can be deleted"})
		return
	}

	if err := DeleteMinerResourceCascade(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func handleGetMinerStatusHistory(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	statuses, total, err := GetMinerStatusHistoryPaged(id, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": statuses, "total": total})
}

func handleGetMinerEvents(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}

	events, total, err := GetMinerEvents(id, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": events, "total": total})
}

func handleUpgradeMiner(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var req struct {
		Category string `json:"category"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := UpgradeMinerFirmware(&UpgradeRequest{
		MinerResourceID: id,
		Category:        req.Category,
	}); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "upgrade command sent"})
}

func handleListMinerBits(c *gin.Context) {
	bits, err := GetAllMinerBits()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": bits})
}

func handleCreateMinerBit(c *gin.Context) {
	var b MinerBit
	if err := c.ShouldBindJSON(&b); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := CreateMinerBit(&b); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": b})
}

func handleListRootfs(c *gin.Context) {
	list, err := GetAllRootfs()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": list})
}

func handleCreateRootfs(c *gin.Context) {
	var r Rootfs
	if err := c.ShouldBindJSON(&r); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := CreateRootfs(&r); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": r})
}

func handleScanFarm(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	task, err := InitiateScanTask(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "scan command sent", "scan_task_id": task.ID})
}

func handleShutdownMiner(c *gin.Context) {
	var req struct {
		No     string `json:"no" binding:"required"`
		Reason string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 4000, "message": err.Error()})
		return
	}
	if err := ShutdownMiner(req.No, req.Reason); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 4000, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 2000, "message": "shutdown command sent"})
}

func handleStartMiner(c *gin.Context) {
	var req struct {
		No string `json:"no" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 4000, "message": err.Error()})
		return
	}
	if err := StartMiner(req.No); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 4000, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 2000, "message": "start command sent"})
}

// ===== VolcMiner control handlers =====

func handlePollMinerStatus(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := PollMinerStatus(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "poll job sent"})
}

func handleMinerControl(action string) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
		if err := ControlMiner(id, action, nil); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": action + " command sent"})
	}
}

func handleMinerLED(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var req struct {
		Type string `json:"type" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := ControlMiner(id, "led", map[string]string{"led_type": req.Type}); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "led command sent"})
}

func handleMinerSetNetwork(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var req struct {
		ConfNettype    string `json:"conf_nettype" binding:"required"`
		ConfHostname   string `json:"conf_hostname" binding:"required"`
		ConfIpaddress  string `json:"conf_ipaddress"`
		ConfNetmask    string `json:"conf_netmask"`
		ConfGateway    string `json:"conf_gateway"`
		ConfDnsservers string `json:"conf_dnsservers"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	params := map[string]string{
		"conf_nettype":    req.ConfNettype,
		"conf_hostname":   req.ConfHostname,
		"conf_ipaddress":  req.ConfIpaddress,
		"conf_netmask":    req.ConfNetmask,
		"conf_gateway":    req.ConfGateway,
		"conf_dnsservers": req.ConfDnsservers,
	}
	if err := SetMinerNetwork(id, params); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "network config command sent"})
}

func handleMinerChangePassword(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var req struct {
		CurPassword string `json:"cur_password" binding:"required"`
		NewPassword string `json:"new_password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := ControlMiner(id, "change_password", map[string]string{
		"cur_password": req.CurPassword,
		"new_password": req.NewPassword,
	}); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "change password command sent"})
}

func handleMinerNetworkDiag(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var req struct {
		DiagType    string `json:"diag_type" binding:"required"`
		DiagAddress string `json:"diag_address" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := ControlMiner(id, "network_diag", map[string]string{
		"diag_type":    req.DiagType,
		"diag_address": req.DiagAddress,
	}); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "network diag command sent"})
}

func handleMinerSetMode(action, paramKey string) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
		var req struct {
			Mode string `json:"mode" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if err := ControlMiner(id, action, map[string]string{paramKey: req.Mode}); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": action + " command sent"})
	}
}

func handleMinerMonitor(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := ControlMiner(id, "monitor", nil); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "monitor command sent"})
}

func handleMinerLogList(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := ControlMiner(id, "log_file_list", nil); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "log list command sent"})
}

func handleMinerLogContent(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	filename := c.Param("filename")
	if err := ControlMiner(id, "kernel_log", map[string]string{"filename": filename}); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "log content command sent"})
}

// ===== Batch operation handlers =====

func handleBatchControl(action string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			MinerIDs []int64 `json:"miner_ids" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		success, failed := BatchControl(req.MinerIDs, action, nil)
		c.JSON(http.StatusOK, gin.H{
			"message": action + " batch command sent",
			"success": success,
			"failed":  failed,
		})
	}
}

func handleBatchConfig(c *gin.Context) {
	var req struct {
		MinerIDs     []int64           `json:"miner_ids" binding:"required"`
		Strategy     map[string]string `json:"strategy" binding:"required"`
		ForceUpgrade bool              `json:"force_upgrade"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	success, failed := BatchSetStrategy(req.MinerIDs, req.Strategy, req.ForceUpgrade)
	c.JSON(http.StatusOK, gin.H{
		"message": "batch config command sent",
		"success": success,
		"failed":  failed,
	})
}

func handleMinerHashrateCurve(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	hours, _ := strconv.Atoi(c.DefaultQuery("hours", "24"))
	if hours <= 0 || hours > 168 {
		hours = 24
	}
	points, err := GetHashrateCurve(id, hours)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": points})
}

func handleBatchUpgrade(c *gin.Context) {
	var req struct {
		MinerIDs []int64 `json:"miner_ids" binding:"required"`
		Category string  `json:"category" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	success, failed := BatchUpgrade(req.MinerIDs, req.Category)
	c.JSON(http.StatusOK, gin.H{
		"message": "batch upgrade command sent",
		"success": success,
		"failed":  failed,
	})
}

// ===== Agent Admin handlers =====

func handleListAgents(c *gin.Context) {
	status := c.Query("status")
	region := c.Query("region")
	agents, err := GetAllAgents(status, region)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": agents})
}

func handleGetAgent(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	a, err := GetAgentByID(id)
	if err != nil || a == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "agent not found"})
		return
	}

	var farms []*Farm
	if a.AgentID != "" {
		allFarms, _ := GetAllFarms("")
		for _, f := range allFarms {
			if f.AgentID == a.AgentID {
				farms = append(farms, f)
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{"data": a, "farms": farms})
}

func handleListAgentLogs(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	a, err := GetAgentByID(id)
	if err != nil || a == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "agent not found"})
		return
	}

	limit := 200
	if v := c.Query("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			limit = n
		}
	}
	if limit > 1000 {
		limit = 1000
	}

	var before *time.Time
	if v := c.Query("before"); v != "" {
		if ts, err := strconv.ParseInt(v, 10, 64); err == nil {
			t := parseAgentLogTime(ts)
			before = &t
		} else if t, err := time.Parse(time.RFC3339, v); err == nil {
			before = &t
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid before"})
			return
		}
	}

	logs, err := ListAgentLogs(a.AgentID, limit, before)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "list logs failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": logs})
}

func handleCreateAgentAdmin(c *gin.Context) {
	var req struct {
		AgentID string  `json:"agent_id" binding:"required"`
		Name    string  `json:"name"`
		Region  string  `json:"region"`
		FarmIDs []int64 `json:"farm_ids"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	a := &Agent{
		AgentID: req.AgentID,
		Name:    req.Name,
		Region:  req.Region,
		Token:   GenerateAgentToken(),
		Status:  string(AgentStatusOffline),
	}
	if a.Name == "" {
		a.Name = a.AgentID
	}
	if err := CreateAgent(a); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if len(req.FarmIDs) > 0 {
		_ = SetAgentFarms(a.ID, req.FarmIDs)
	}
	farms, _ := GetAgentFarms(a.ID)
	c.JSON(http.StatusOK, gin.H{"data": a, "farms": farms})
}

func handleUpdateAgentAdmin(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	existing, err := GetAgentByID(id)
	if err != nil || existing == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "agent not found"})
		return
	}

	var req struct {
		Name    string  `json:"name"`
		Region  string  `json:"region"`
		FarmIDs []int64 `json:"farm_ids"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.Name != "" {
		existing.Name = req.Name
	}
	if req.Region != "" {
		existing.Region = req.Region
	}
	if err := UpdateAgent(existing); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if req.FarmIDs != nil {
		_ = SetAgentFarms(existing.ID, req.FarmIDs)
	}
	farms, _ := GetAgentFarms(existing.ID)
	c.JSON(http.StatusOK, gin.H{"data": existing, "farms": farms})
}

func handleDeleteAgentAdmin(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := DeleteAgent(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func handleRegenerateAgentToken(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	existing, err := GetAgentByID(id)
	if err != nil || existing == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "agent not found"})
		return
	}
	existing.Token = GenerateAgentToken()
	if err := UpdateAgent(existing); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": existing})
}

func handleGetAgentFarmsAdmin(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	farms, err := GetAgentFarms(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": farms})
}

func handleListScanTasks(c *gin.Context) {
	farmID, _ := strconv.ParseInt(c.Query("farm_id"), 10, 64)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}

	tasks, total, err := GetScanTasks(farmID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": tasks, "total": total, "page": page, "page_size": pageSize})
}

func handleGetScanTask(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	task, err := GetScanTaskByID(id)
	if err != nil || task == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "scan task not found"})
		return
	}
	results, _ := GetScanResults(task.ID)
	c.JSON(http.StatusOK, gin.H{"data": task, "results": results})
}

func handleBatchShutdown(c *gin.Context) {
	var req struct {
		MinerIDs []int64 `json:"miner_ids" binding:"required"`
		Reason   string  `json:"reason"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	success, failed := 0, 0
	for _, id := range req.MinerIDs {
		miner, err := GetMinerResourceByID(id)
		if err != nil || miner == nil || miner.No == "" {
			failed++
			continue
		}
		if err := ShutdownMiner(miner.No, req.Reason); err != nil {
			failed++
		} else {
			success++
		}
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "batch shutdown command sent",
		"success": success,
		"failed":  failed,
	})
}

func handleBatchStart(c *gin.Context) {
	var req struct {
		MinerIDs []int64 `json:"miner_ids" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	success, failed := 0, 0
	for _, id := range req.MinerIDs {
		miner, err := GetMinerResourceByID(id)
		if err != nil || miner == nil || miner.No == "" {
			failed++
			continue
		}
		if err := StartMiner(miner.No); err != nil {
			failed++
		} else {
			success++
		}
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "batch start command sent",
		"success": success,
		"failed":  failed,
	})
}

func handleTemperatureOverview(c *gin.Context) {
	farmID, _ := strconv.ParseInt(c.Query("farm_id"), 10, 64)
	miners, dist, err := GetMinersTemperature(farmID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{
		"miners":       miners,
		"distribution": dist,
	}})
}

func handleDashboard(c *gin.Context) {
	farms, _ := GetAllFarms("")
	totalMiners, _, _ := GetMinerResources(0, "", 1, 1)
	boundMiners, _, _ := GetMinerResources(0, "bound", 1, 1)

	var totalFarms int
	var runningFarms int
	if farms != nil {
		totalFarms = len(farms)
		for _, f := range farms {
			if f.Status == string(FarmStatusRunning) {
				runningFarms++
			}
		}
	}

	allAgents, _ := GetAllAgents("", "")
	totalAgents := 0
	onlineAgents := 0
	if allAgents != nil {
		totalAgents = len(allAgents)
		for _, a := range allAgents {
			if a.Status == string(AgentStatusOnline) {
				onlineAgents++
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"total_farms":   totalFarms,
			"running_farms": runningFarms,
			"total_miners":  len(totalMiners),
			"bound_miners":  len(boundMiners),
			"total_agents":  totalAgents,
			"online_agents": onlineAgents,
		},
	})
}

type workerStat struct {
	Worker  string `json:"worker"`
	Total   int    `json:"total"`
	Online  int    `json:"online"`
	Offline int    `json:"offline"`
}

type farmWorkerSummary struct {
	FarmID   int64        `json:"farm_id"`
	FarmName string       `json:"farm_name"`
	FarmCode string       `json:"farm_code"`
	Total    int          `json:"total"`
	Online   int          `json:"online"`
	Workers  []workerStat `json:"workers"`
}

func extractWorkerName(minerConf, poolInfo string) string {
	// Legacy: platform-owned miner_conf stores normalized pool1 user.
	if w := extractWorkerFromMinerConf(minerConf); w != "" {
		return normalizeWorkerGroupKey(w)
	}
	// VolcMiner: pool_info comes from miner firmware status and contains pool_details[].user.
	if w := extractWorkerFromPoolInfo(poolInfo); w != "" {
		return normalizeWorkerGroupKey(w)
	}
	return ""
}

// normalizeWorkerGroupKey groups worker names by splitting with '.' and dropping
// the last segment.
//
// Examples:
//
//	"user.worker1"      -> "user"
//	"user.sub.worker1"  -> "user.sub"
//	"user"              -> "user"
func normalizeWorkerGroupKey(worker string) string {
	w := strings.TrimSpace(worker)
	if w == "" {
		return ""
	}

	parts := strings.Split(w, ".")
	if len(parts) <= 1 {
		return w
	}

	prefix := strings.Join(parts[:len(parts)-1], ".")
	prefix = strings.TrimSpace(prefix)
	if prefix == "" {
		return w
	}
	return prefix
}

func extractWorkerFromMinerConf(minerConf string) string {
	if minerConf == "" {
		return ""
	}
	var conf map[string]string
	if err := json.Unmarshal([]byte(minerConf), &conf); err != nil {
		return ""
	}
	return conf["_bb_pool1user"]
}

func extractWorkerFromPoolInfo(poolInfo string) string {
	if poolInfo == "" {
		return ""
	}
	type poolDetail struct {
		Index string `json:"index"`
		User  string `json:"user"`
	}
	type poolInfoPayload struct {
		PoolDetails []poolDetail `json:"pool_details"`
	}
	var p poolInfoPayload
	if err := json.Unmarshal([]byte(poolInfo), &p); err != nil {
		return ""
	}
	if len(p.PoolDetails) == 0 {
		return ""
	}
	// Prefer index=0 (primary pool), fallback to first non-empty user.
	for _, d := range p.PoolDetails {
		if d.Index == "0" && d.User != "" {
			return d.User
		}
	}
	for _, d := range p.PoolDetails {
		if d.User != "" {
			return d.User
		}
	}
	return ""
}

func handleDashboardWorkers(c *gin.Context) {
	farms, err := GetAllFarms("")
	if err != nil || len(farms) == 0 {
		c.JSON(http.StatusOK, gin.H{"data": []interface{}{}})
		return
	}

	result := make([]farmWorkerSummary, 0, len(farms))
	for _, farm := range farms {
		miners, _, _ := GetMinerResources(farm.ID, "", 1, 100000)

		workerMap := map[string]*workerStat{}
		farmOnline := 0
		cutoff := time.Now().Add(-10 * time.Minute)
		for _, m := range miners {
			worker := extractWorkerName(m.MinerConf, m.PoolInfo)
			if worker == "" {
				worker = "(未配置)"
			}
			if _, ok := workerMap[worker]; !ok {
				workerMap[worker] = &workerStat{Worker: worker}
			}
			workerMap[worker].Total++
			if m.HeartbeatTime != nil && m.HeartbeatTime.After(cutoff) {
				workerMap[worker].Online++
				farmOnline++
			} else {
				workerMap[worker].Offline++
			}
		}

		workers := make([]workerStat, 0, len(workerMap))
		for _, w := range workerMap {
			workers = append(workers, *w)
		}
		sort.Slice(workers, func(i, j int) bool {
			return workers[i].Total > workers[j].Total
		})

		result = append(result, farmWorkerSummary{
			FarmID:   farm.ID,
			FarmName: farm.Name,
			FarmCode: farm.Code,
			Total:    len(miners),
			Online:   farmOnline,
			Workers:  workers,
		})
	}

	// sort farms by total miners desc
	sort.Slice(result, func(i, j int) bool {
		return result[i].Total > result[j].Total
	})

	c.JSON(http.StatusOK, gin.H{"data": result})
}

// handleMinerDebug sends a debug proxy request for a known miner (by ID).
// Brand auth info is auto-populated from the miner's associated brand.
func handleMinerDebug(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	miner, err := GetMinerResourceByID(id)
	if err != nil || miner == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "miner not found"})
		return
	}

	var req struct {
		CGIPath string `json:"cgi_path" binding:"required"`
		Method  string `json:"method"`
		Body    string `json:"body,omitempty"`
		Timeout int    `json:"timeout,omitempty"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	f, _ := GetFarmByID(miner.FarmID)
	farmCode := ""
	if f != nil {
		farmCode = f.Code
	}
	if farmCode == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "miner has no associated farm"})
		return
	}

	debugReq := DebugProxyRequest{
		MinerID:  id,
		IP:       miner.IP,
		FarmCode: farmCode,
		CGIPath:  req.CGIPath,
		Method:   req.Method,
		Body:     req.Body,
		Timeout:  req.Timeout,
	}

	if miner.Brand != "" {
		brand, _ := GetMinerBrandByCode(miner.Brand)
		if brand != nil {
			debugReq.Username = brand.DefaultUser
			debugReq.Password = brand.DefaultPass
			debugReq.AuthType = brand.AuthType
			debugReq.Port = brand.DefaultPort
		}
	}

	result, err := SendDebugRequest(debugReq)
	if err != nil {
		c.JSON(http.StatusGatewayTimeout, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": result})
}

// handleMinerDebugDirect sends a debug proxy request with explicit IP and farm code.
func handleMinerDebugDirect(c *gin.Context) {
	var req struct {
		IP       string `json:"ip" binding:"required"`
		FarmCode string `json:"farm_code" binding:"required"`
		CGIPath  string `json:"cgi_path" binding:"required"`
		Method   string `json:"method"`
		Body     string `json:"body,omitempty"`
		Timeout  int    `json:"timeout,omitempty"`
		Scheme   string `json:"scheme,omitempty"`
		Port     int    `json:"port,omitempty"`
		Username string `json:"username,omitempty"`
		Password string `json:"password,omitempty"`
		AuthType string `json:"auth_type,omitempty"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := SendDebugRequest(DebugProxyRequest{
		IP:       req.IP,
		FarmCode: req.FarmCode,
		CGIPath:  req.CGIPath,
		Method:   req.Method,
		Body:     req.Body,
		Timeout:  req.Timeout,
		Scheme:   req.Scheme,
		Port:     req.Port,
		Username: req.Username,
		Password: req.Password,
		AuthType: req.AuthType,
	})
	if err != nil {
		c.JSON(http.StatusGatewayTimeout, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": result})
}

// ===== Agent Version Management =====

const agentVersionStorageDir = "data/agent-versions"

func handleListAgentVersions(c *gin.Context) {
	versions, err := ListAgentVersions()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": versions})
}

func handleUploadAgentVersion(c *gin.Context) {
	version := c.PostForm("version")
	platform := c.PostForm("platform")
	description := c.PostForm("description")

	if version == "" || platform == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "version and platform are required"})
		return
	}

	existing, _ := GetAgentVersionByVersionPlatform(version, platform)
	if existing != nil {
		c.JSON(http.StatusConflict, gin.H{"error": fmt.Sprintf("version %s for platform %s already exists", version, platform)})
		return
	}

	file, _, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file is required"})
		return
	}
	defer file.Close()

	dir := filepath.Join(agentVersionStorageDir, version, platform)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create storage dir"})
		return
	}

	destPath := filepath.Join(dir, "agent-binary")
	dest, err := os.Create(destPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create file"})
		return
	}

	hasher := sha256.New()
	writer := io.MultiWriter(dest, hasher)
	written, err := io.Copy(writer, file)
	dest.Close()
	if err != nil {
		_ = os.Remove(destPath)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to write file"})
		return
	}

	checksum := hex.EncodeToString(hasher.Sum(nil))

	av := &AgentVersion{
		Version:     version,
		Platform:    platform,
		Description: description,
		SHA256:      checksum,
		FileSize:    written,
		FilePath:    destPath,
		IsActive:    true,
	}

	if err := CreateAgentVersion(av); err != nil {
		_ = os.Remove(destPath)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": av})
}

func handleUpdateAgentVersion(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	ver, err := GetAgentVersionByID(id)
	if err != nil || ver == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "version not found"})
		return
	}

	var req struct {
		Description *string `json:"description"`
		IsActive    *bool   `json:"is_active"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Description != nil {
		ver.Description = *req.Description
	}
	if req.IsActive != nil {
		ver.IsActive = *req.IsActive
	}

	if err := UpdateAgentVersion(ver); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": ver})
}

func handleDeleteAgentVersion(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	ver, err := GetAgentVersionByID(id)
	if err != nil || ver == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "version not found"})
		return
	}

	if ver.FilePath != "" {
		_ = os.Remove(ver.FilePath)
		_ = os.Remove(filepath.Dir(ver.FilePath))
	}

	if err := DeleteAgentVersion(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

// ===== Agent Upgrade =====

func handleUpgradeAgent(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	agent, err := GetAgentByID(id)
	if err != nil || agent == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "agent not found"})
		return
	}

	var req struct {
		VersionID int64 `json:"version_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ver, err := GetAgentVersionByID(req.VersionID)
	if err != nil || ver == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "version not found"})
		return
	}

	if !ver.IsActive {
		c.JSON(http.StatusBadRequest, gin.H{"error": "version is not active"})
		return
	}

	task := &AgentUpgradeTask{
		AgentDBID:     agent.ID,
		AgentID:       agent.AgentID,
		TargetVersion: ver.Version,
		Status:        string(UpgradeStatusPending),
	}
	if err := CreateAgentUpgradeTask(task); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if IsAgentWSConnected(agent.AgentID) {
		go func() {
			if err := StreamBinaryToAgent(agent.AgentID, ver); err != nil {
				now := time.Now()
				task.Status = string(UpgradeStatusFailed)
				task.ErrorMsg = err.Error()
				task.UpdatedAt = now
				_ = UpdateAgentUpgradeTask(task)
				logger.Error("upgrade stream failed",
					zap.String("agent_id", agent.AgentID),
					zap.Error(err))
			} else {
				now := time.Now()
				task.Status = string(UpgradeStatusSending)
				task.UpdatedAt = now
				_ = UpdateAgentUpgradeTask(task)
			}
		}()
		c.JSON(http.StatusOK, gin.H{"message": "upgrade started", "task_id": task.ID, "online": true})
	} else {
		c.JSON(http.StatusOK, gin.H{"message": "upgrade queued (agent offline)", "task_id": task.ID, "online": false})
	}
}

func handleListAgentUpgradeTasks(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	tasks, err := ListAgentUpgradeTasks(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": tasks})
}
