package heartbeat

import (
	"net"
	"os"
	"runtime"
	"time"

	"volcminer-agent/config"
	"volcminer-agent/utils"
	"volcminer-agent/version"

	"go.uber.org/zap"
)

const (
	defaultHeartbeatQueue = "agent_heartbeat"
	interval              = 60 * time.Second
)

type Message struct {
	AgentID        string   `json:"agent_id"`
	FarmCodes      []string `json:"farm_codes"`
	Version        string   `json:"version"`
	Hostname       string   `json:"hostname"`
	IP             string   `json:"ip"`
	OS             string   `json:"os"`
	MaxConcurrency int      `json:"max_concurrency"`
	Uptime         int64    `json:"uptime"`
}

func Start(stopCh <-chan struct{}) {
	cfg := config.Get()

	queue := defaultHeartbeatQueue
	if cfg.ReportQueues.AgentHeartbeat != "" {
		queue = cfg.ReportQueues.AgentHeartbeat
	}

	if _, err := utils.DeclareQueue(queue); err != nil {
		config.Logger.Error("declare heartbeat queue failed", zap.Error(err))
	}

	hostname, _ := os.Hostname()
	localIP := getLocalIP()
	startTime := time.Now()

	sendHeartbeat(cfg, queue, hostname, localIP, startTime)

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			sendHeartbeat(cfg, queue, hostname, localIP, startTime)
		case <-stopCh:
			config.Logger.Info("heartbeat stopped")
			return
		}
	}
}

func sendHeartbeat(cfg *config.Config, queue, hostname, localIP string, startTime time.Time) {
	msg := Message{
		AgentID:        cfg.AgentID,
		FarmCodes:      cfg.FarmCodes,
		Version:        version.Version,
		Hostname:       hostname,
		IP:             localIP,
		OS:             runtime.GOOS + "/" + runtime.GOARCH,
		MaxConcurrency: cfg.MaxConcurrency,
		Uptime:         int64(time.Since(startTime).Seconds()),
	}

	if err := utils.Publish(queue, msg); err != nil {
		config.Logger.Error("send heartbeat failed", zap.Error(err))
		return
	}
	config.Logger.Debug("heartbeat sent", zap.String("agent_id", cfg.AgentID))
}

func getLocalIP() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return ""
	}
	var fallback string
	for _, addr := range addrs {
		ipnet, ok := addr.(*net.IPNet)
		if !ok || ipnet.IP.IsLoopback() || ipnet.IP.To4() == nil {
			continue
		}
		ip4 := ipnet.IP.To4()
		if ip4[0] == 169 && ip4[1] == 254 {
			continue
		}
		isPrivate := (ip4[0] == 10) ||
			(ip4[0] == 172 && ip4[1] >= 16 && ip4[1] <= 31) ||
			(ip4[0] == 192 && ip4[1] == 168)
		if isPrivate {
			return ipnet.IP.String()
		}
		if fallback == "" {
			fallback = ipnet.IP.String()
		}
	}
	return fallback
}
