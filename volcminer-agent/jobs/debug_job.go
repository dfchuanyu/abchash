package jobs

import (
	"encoding/json"
	"fmt"

	"volcminer-agent/config"
	"volcminer-agent/minerapi"
	"volcminer-agent/reporter"

	"go.uber.org/zap"
)

type DebugJobMessage struct {
	DebugID  string `json:"debug_id"`
	IP       string `json:"ip"`
	FarmCode string `json:"farm_code"`
	CGIPath  string `json:"cgi_path"`
	Method   string `json:"method,omitempty"`
	Body     string `json:"body,omitempty"`
	Timeout  int    `json:"timeout,omitempty"`
	Scheme   string `json:"scheme,omitempty"`
	Port     int    `json:"port,omitempty"`
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
	AuthType string `json:"auth_type,omitempty"`
}

func handleDebugJob(body []byte) error {
	var msg DebugJobMessage
	if err := json.Unmarshal(body, &msg); err != nil {
		return fmt.Errorf("unmarshal debug job: %w", err)
	}

	config.Logger.Info("debug job received",
		zap.String("debug_id", msg.DebugID),
		zap.String("ip", msg.IP),
		zap.String("cgi_path", msg.CGIPath),
	)

	debugResp := minerapi.ProxyRequest(minerapi.DebugRequest{
		IP:       msg.IP,
		CGIPath:  msg.CGIPath,
		Method:   msg.Method,
		Body:     msg.Body,
		Timeout:  msg.Timeout,
		Scheme:   msg.Scheme,
		Port:     msg.Port,
		Username: msg.Username,
		Password: msg.Password,
		AuthType: msg.AuthType,
	})

	result := reporter.TaskResult{
		FarmCode: msg.FarmCode,
		Category: "debug",
		IP:       msg.IP,
		Success:  debugResp.Error == "",
		ErrorMsg: debugResp.Error,
		Data: map[string]interface{}{
			"debug_id":         msg.DebugID,
			"request_url":      debugResp.RequestURL,
			"request_method":   debugResp.RequestMethod,
			"request_body":     debugResp.RequestBody,
			"status_code":      debugResp.StatusCode,
			"response_headers": debugResp.ResponseHeaders,
			"response_body":    debugResp.ResponseBody,
			"elapsed_ms":       debugResp.ElapsedMs,
		},
	}

	return reporter.ReportTaskResult(result)
}
