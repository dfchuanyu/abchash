package farm

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"cloud-platform/backend/internal/shared/logger"
	"cloud-platform/backend/internal/shared/rabbitmq"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

const QueueMinerDebug = "miner_debug"

// DebugProxyRequest is the admin-facing request for debugging a miner.
type DebugProxyRequest struct {
	MinerID  int64  `json:"miner_id"`
	IP       string `json:"ip"`
	FarmCode string `json:"farm_code"`
	CGIPath  string `json:"cgi_path" binding:"required"`
	Method   string `json:"method"`
	Body     string `json:"body,omitempty"`
	Timeout  int    `json:"timeout,omitempty"`
	// Brand overrides
	Scheme   string `json:"scheme,omitempty"`
	Port     int    `json:"port,omitempty"`
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
	AuthType string `json:"auth_type,omitempty"`
}

// DebugProxyResponse is the full request/response captured by the agent.
type DebugProxyResponse struct {
	DebugID         string            `json:"debug_id"`
	RequestURL      string            `json:"request_url"`
	RequestMethod   string            `json:"request_method"`
	RequestBody     string            `json:"request_body,omitempty"`
	StatusCode      int               `json:"status_code"`
	ResponseHeaders map[string]string `json:"response_headers"`
	ResponseBody    string            `json:"response_body"`
	ElapsedMs       int64             `json:"elapsed_ms"`
	Error           string            `json:"error,omitempty"`
}

var debugPending sync.Map // debug_id -> chan *DebugProxyResponse

// SendDebugRequest publishes a debug task and waits synchronously for the result.
func SendDebugRequest(req DebugProxyRequest) (*DebugProxyResponse, error) {
	debugID := uuid.New().String()

	if req.Method == "" {
		req.Method = "POST"
	}
	waitTimeout := 60 * time.Second
	if req.Timeout > 0 {
		waitTimeout = time.Duration(req.Timeout+10) * time.Second
	}

	ch := make(chan *DebugProxyResponse, 1)
	debugPending.Store(debugID, ch)
	defer debugPending.Delete(debugID)

	msg := map[string]interface{}{
		"debug_id":  debugID,
		"ip":        req.IP,
		"farm_code": req.FarmCode,
		"cgi_path":  req.CGIPath,
		"method":    req.Method,
		"body":      req.Body,
		"timeout":   req.Timeout,
		"scheme":    req.Scheme,
		"port":      req.Port,
		"username":  req.Username,
		"password":  req.Password,
		"auth_type": req.AuthType,
	}

	queue := FarmQueue(QueueMinerDebug, req.FarmCode)
	if err := rabbitmq.Publish(queue, msg); err != nil {
		return nil, fmt.Errorf("publish debug task: %w", err)
	}

	logger.Info("debug request sent",
		zap.String("debug_id", debugID),
		zap.String("ip", req.IP),
		zap.String("cgi_path", req.CGIPath),
	)

	select {
	case result := <-ch:
		return result, nil
	case <-time.After(waitTimeout):
		return nil, fmt.Errorf("debug request timed out after %v", waitTimeout)
	}
}

// NotifyDebugResult is called when a debug result arrives from the agent.
// It unblocks the waiting SendDebugRequest call.
func NotifyDebugResult(msg AgentResultMessage) {
	dataBytes, err := json.Marshal(msg.Data)
	if err != nil {
		logger.Error("marshal debug result data", zap.Error(err))
		return
	}

	var data struct {
		DebugID         string            `json:"debug_id"`
		RequestURL      string            `json:"request_url"`
		RequestMethod   string            `json:"request_method"`
		RequestBody     string            `json:"request_body"`
		StatusCode      int               `json:"status_code"`
		ResponseHeaders map[string]string `json:"response_headers"`
		ResponseBody    string            `json:"response_body"`
		ElapsedMs       int64             `json:"elapsed_ms"`
	}
	if err := json.Unmarshal(dataBytes, &data); err != nil {
		logger.Error("unmarshal debug result data", zap.Error(err))
		return
	}

	result := &DebugProxyResponse{
		DebugID:         data.DebugID,
		RequestURL:      data.RequestURL,
		RequestMethod:   data.RequestMethod,
		RequestBody:     data.RequestBody,
		StatusCode:      data.StatusCode,
		ResponseHeaders: data.ResponseHeaders,
		ResponseBody:    data.ResponseBody,
		ElapsedMs:       data.ElapsedMs,
	}
	if !msg.Success {
		result.Error = msg.ErrorMsg
	}

	v, ok := debugPending.Load(data.DebugID)
	if !ok {
		logger.Warn("debug result arrived but no waiter found",
			zap.String("debug_id", data.DebugID))
		return
	}

	ch := v.(chan *DebugProxyResponse)
	select {
	case ch <- result:
		logger.Info("debug result delivered", zap.String("debug_id", data.DebugID))
	default:
		logger.Warn("debug result channel full", zap.String("debug_id", data.DebugID))
	}
}
