package bootstrap

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"time"

	"volcminer-agent/config"

	"github.com/go-resty/resty/v2"
	"go.uber.org/zap"
)

type RegisterResponse struct {
	AgentID   string                       `json:"agent_id"`
	Farms     []FarmInfo                   `json:"farms"`
	FarmCodes []string                     `json:"farm_codes"`
	RabbitMQ  RabbitMQInfo                 `json:"rabbitmq"`
	Queues    map[string]config.QueueMap   `json:"queues"`
	ReportQs  config.ReportQueues          `json:"report_queues"`
	WSURL     string                       `json:"ws_url"`
}

type FarmInfo struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	Username string `json:"username"`
	Password string `json:"password"`
}

type RabbitMQInfo struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username"`
	Password string `json:"password"`
	VHost    string `json:"vhost"`
}

// Register calls POST /agent/register with Bearer Token and populates config
// with the returned MQ credentials, farm list, and queue mappings.
func Register(cfg *config.Config, logger *zap.Logger) error {
	client := resty.New()
	client.SetTimeout(30 * time.Second)
	client.SetTLSClientConfig(&tls.Config{InsecureSkipVerify: true})

	url := fmt.Sprintf("%s/agent/register", cfg.FarmAPIURL)
	logger.Info("registering with Farm API", zap.String("url", url))

	resp, err := client.R().
		SetHeader("Authorization", "Bearer "+cfg.AgentToken).
		Post(url)
	if err != nil {
		return fmt.Errorf("register API call failed: %w", err)
	}
	if resp.StatusCode() != 200 {
		return fmt.Errorf("register API returned %d: %s", resp.StatusCode(), resp.String())
	}

	var result RegisterResponse
	if err := json.Unmarshal(resp.Body(), &result); err != nil {
		return fmt.Errorf("parse register response: %w", err)
	}

	if result.AgentID == "" {
		return fmt.Errorf("register response missing agent_id")
	}

	cfg.AgentID = result.AgentID
	cfg.FarmCodes = result.FarmCodes
	cfg.Queues = result.Queues
	cfg.ReportQueues = result.ReportQs

	cfg.RabbitMQ = config.RabbitMQConfig{
		Host:     result.RabbitMQ.Host,
		Port:     result.RabbitMQ.Port,
		Username: result.RabbitMQ.Username,
		Password: result.RabbitMQ.Password,
		VHost:    result.RabbitMQ.VHost,
	}
	cfg.WSURL = result.WSURL

	if len(result.Farms) > 0 {
		first := result.Farms[0]
		if cfg.Miner.Username == "" || cfg.Miner.Username == "root" {
			cfg.Miner.Username = first.Username
		}
		if cfg.Miner.Password == "" || cfg.Miner.Password == "root" {
			cfg.Miner.Password = first.Password
		}
	}

	logger.Info("registered successfully",
		zap.String("agent_id", result.AgentID),
		zap.Strings("farm_codes", result.FarmCodes),
		zap.String("mq_host", fmt.Sprintf("%s:%d", result.RabbitMQ.Host, result.RabbitMQ.Port)),
	)

	return nil
}
