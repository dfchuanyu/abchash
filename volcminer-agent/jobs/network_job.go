package jobs

import (
	"encoding/json"
	"fmt"

	"volcminer-agent/config"
	"volcminer-agent/reporter"

	"go.uber.org/zap"
)

type NetworkJobMessage struct {
	IP             string `json:"ip"`
	FarmCode       string `json:"farm_code"`
	Brand          string `json:"brand"`
	ConfNettype    string `json:"conf_nettype"`
	ConfHostname   string `json:"conf_hostname"`
	ConfIpaddress  string `json:"conf_ipaddress,omitempty"`
	ConfNetmask    string `json:"conf_netmask,omitempty"`
	ConfGateway    string `json:"conf_gateway,omitempty"`
	ConfDnsservers string `json:"conf_dnsservers,omitempty"`
}

func handleNetworkJob(body []byte) error {
	var msg NetworkJobMessage
	if err := json.Unmarshal(body, &msg); err != nil {
		return fmt.Errorf("unmarshal network job: %w", err)
	}

	config.Logger.Info("network job received",
		zap.String("ip", msg.IP),
		zap.String("brand", msg.Brand),
		zap.String("nettype", msg.ConfNettype),
	)

	adapter := resolveAdapter(msg.Brand)
	if adapter == nil {
		return fmt.Errorf("no adapter for brand %q", msg.Brand)
	}

	conf := map[string]string{
		"conf_nettype":    msg.ConfNettype,
		"conf_hostname":   msg.ConfHostname,
		"conf_ipaddress":  msg.ConfIpaddress,
		"conf_netmask":    msg.ConfNetmask,
		"conf_gateway":    msg.ConfGateway,
		"conf_dnsservers": msg.ConfDnsservers,
	}

	err := adapter.SetNetworkConf(msg.IP, conf)

	result := reporter.TaskResult{
		FarmCode: msg.FarmCode,
		Category: "network_conf",
		IP:       msg.IP,
		Success:  err == nil,
	}
	if err != nil {
		result.ErrorMsg = err.Error()
		config.Logger.Error("set network conf failed", zap.String("ip", msg.IP), zap.Error(err))
	}

	return reporter.ReportTaskResult(result)
}
