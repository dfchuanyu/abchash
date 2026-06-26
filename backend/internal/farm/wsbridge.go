package farm

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"cloud-platform/backend/internal/shared/logger"
	"cloud-platform/backend/internal/shared/rabbitmq"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	amqp "github.com/rabbitmq/amqp091-go"
	"go.uber.org/zap"
)

var wsUpgrader = websocket.Upgrader{
	CheckOrigin:     func(r *http.Request) bool { return true },
	ReadBufferSize:  4096,
	WriteBufferSize: 65536,
}

// agentWSRegistry tracks active WebSocket connections by agent_id.
var agentWSRegistry sync.Map

// WSEnvelope is the message envelope for agent WebSocket communication.
type WSEnvelope struct {
	Type    string          `json:"type"`
	ID      string          `json:"id,omitempty"`
	Queue   string          `json:"queue,omitempty"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

type agentWSBridge struct {
	ws      *websocket.Conn
	agent   *Agent
	amqpCh  *amqp.Channel
	pending map[string]amqp.Delivery
	mu      sync.Mutex
	writeMu sync.Mutex
	done    chan struct{}
}

func handleAgentWebSocket(c *gin.Context) {
	agent, exists := c.Get("agent")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "agent not identified"})
		return
	}
	ag := agent.(*Agent)

	farms, _ := GetAgentFarms(ag.ID)
	var farmCodes []string
	for _, f := range farms {
		farmCodes = append(farmCodes, f.Code)
	}

	ws, err := wsUpgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		logger.Error("ws bridge: upgrade failed", zap.Error(err))
		return
	}

	bridge := &agentWSBridge{
		ws:      ws,
		agent:   ag,
		pending: make(map[string]amqp.Delivery),
		done:    make(chan struct{}),
	}
	defer bridge.cleanup()

	ch, err := rabbitmq.NewChannel()
	if err != nil {
		logger.Error("ws bridge: create amqp channel failed", zap.Error(err))
		return
	}
	bridge.amqpCh = ch
	_ = ch.Qos(10, 0, false)

	connPayload, _ := json.Marshal(map[string]interface{}{
		"agent_id":   ag.AgentID,
		"farm_codes": farmCodes,
	})
	if err := bridge.writeJSON(WSEnvelope{Type: "connected", Payload: connPayload}); err != nil {
		logger.Error("ws bridge: send connected failed", zap.Error(err))
		return
	}

	logger.Info("ws bridge: agent connected",
		zap.String("agent_id", ag.AgentID),
		zap.Strings("farm_codes", farmCodes),
	)

	agentWSRegistry.Store(ag.AgentID, bridge)

	go bridge.pushPendingUpgrades()

	taskBases := []string{QueueMinerUpgrade, QueueMinerStatus, QueueScanMiners, QueueMinerControl, QueueMinerNetwork, QueueMinerDebug}
	for _, code := range farmCodes {
		for _, base := range taskBases {
			q := FarmQueue(base, code)
			if err := bridge.startConsumer(q); err != nil {
				logger.Error("ws bridge: start consumer failed",
					zap.String("queue", q), zap.Error(err))
			}
		}
	}

	ws.SetReadDeadline(time.Now().Add(120 * time.Second))
	ws.SetPongHandler(func(string) error {
		ws.SetReadDeadline(time.Now().Add(120 * time.Second))
		return nil
	})

	go bridge.pingLoop()
	bridge.readLoop()
}

func (b *agentWSBridge) startConsumer(queue string) error {
	_, err := b.amqpCh.QueueDeclare(queue, true, false, false, false, nil)
	if err != nil {
		return fmt.Errorf("declare %s: %w", queue, err)
	}

	tag := fmt.Sprintf("wsbridge-%s-%s", b.agent.AgentID, queue)
	msgs, err := b.amqpCh.Consume(queue, tag, false, false, false, false, nil)
	if err != nil {
		return fmt.Errorf("consume %s: %w", queue, err)
	}

	go func() {
		for {
			select {
			case d, ok := <-msgs:
				if !ok {
					return
				}
				if !json.Valid(d.Body) {
					preview := d.Body
					if len(preview) > 200 {
						preview = preview[:200]
					}
					logger.Error("ws bridge: discarding non-JSON message",
						zap.String("queue", queue),
						zap.Uint64("delivery_tag", d.DeliveryTag),
						zap.ByteString("body_preview", preview))
					_ = d.Nack(false, false)
					continue
				}

				msgID := fmt.Sprintf("%s-%d", queue, d.DeliveryTag)

				b.mu.Lock()
				b.pending[msgID] = d
				b.mu.Unlock()

				env := WSEnvelope{
					Type:    "task",
					ID:      msgID,
					Queue:   queue,
					Payload: d.Body,
				}
				if err := b.writeJSON(env); err != nil {
					logger.Error("ws bridge: write task failed", zap.Error(err))
					b.mu.Lock()
					delete(b.pending, msgID)
					b.mu.Unlock()
					_ = d.Nack(false, false)
				}
			case <-b.done:
				return
			}
		}
	}()

	return nil
}

func (b *agentWSBridge) readLoop() {
	for {
		var env WSEnvelope
		if err := b.ws.ReadJSON(&env); err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				logger.Error("ws bridge: read error", zap.Error(err))
			}
			return
		}

		switch env.Type {
		case "ack":
			b.handleAck(env.ID)
		case "nack":
			b.handleNack(env.ID)
		case "publish":
			b.handlePublish(env.Queue, env.Payload)
		}
	}
}

func (b *agentWSBridge) handleAck(msgID string) {
	b.mu.Lock()
	d, ok := b.pending[msgID]
	delete(b.pending, msgID)
	b.mu.Unlock()

	if ok {
		_ = d.Ack(false)
	}
}

func (b *agentWSBridge) handleNack(msgID string) {
	b.mu.Lock()
	d, ok := b.pending[msgID]
	delete(b.pending, msgID)
	b.mu.Unlock()

	if ok {
		_ = d.Nack(false, true)
	}
}

func (b *agentWSBridge) handlePublish(queue string, payload json.RawMessage) {
	if err := rabbitmq.Publish(queue, payload); err != nil {
		logger.Error("ws bridge: publish to mq failed",
			zap.String("queue", queue), zap.Error(err))
	}
}

func (b *agentWSBridge) writeJSON(v interface{}) error {
	b.writeMu.Lock()
	defer b.writeMu.Unlock()
	return b.ws.WriteJSON(v)
}

func (b *agentWSBridge) pingLoop() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			b.writeMu.Lock()
			err := b.ws.WriteControl(websocket.PingMessage, nil, time.Now().Add(5*time.Second))
			b.writeMu.Unlock()
			if err != nil {
				return
			}
		case <-b.done:
			return
		}
	}
}

func (b *agentWSBridge) cleanup() {
	close(b.done)

	agentWSRegistry.Delete(b.agent.AgentID)

	b.mu.Lock()
	for id, d := range b.pending {
		_ = d.Nack(false, true)
		delete(b.pending, id)
	}
	b.mu.Unlock()

	if b.amqpCh != nil {
		_ = b.amqpCh.Close()
	}

	_ = b.ws.Close()

	logger.Info("ws bridge: agent disconnected", zap.String("agent_id", b.agent.AgentID))
}

func (b *agentWSBridge) writeBinary(data []byte) error {
	b.writeMu.Lock()
	defer b.writeMu.Unlock()
	return b.ws.WriteMessage(websocket.BinaryMessage, data)
}

func (b *agentWSBridge) pushPendingUpgrades() {
	tasks, err := GetPendingUpgradeTasksForAgent(b.agent.AgentID)
	if err != nil || len(tasks) == 0 {
		return
	}

	for _, task := range tasks {
		// Agent reports OS as "windows/amd64"; versions are stored as "windows-amd64".
		// Normalize by replacing "/" with "-" so the lookup always matches.
		platform := strings.ReplaceAll(b.agent.OS, "/", "-")
		if platform == "" {
			platform = "linux-amd64"
		}

		ver, err := GetAgentVersionByVersionPlatform(task.TargetVersion, platform)
		if err != nil || ver == nil {
			logger.Warn("ws bridge: pending upgrade version not found",
				zap.String("version", task.TargetVersion),
				zap.String("platform", platform))
			continue
		}

		go func(t *AgentUpgradeTask, v *AgentVersion) {
			if err := streamBinaryToBridge(b, v); err != nil {
				now := time.Now()
				t.Status = string(UpgradeStatusFailed)
				t.ErrorMsg = err.Error()
				t.UpdatedAt = now
				_ = UpdateAgentUpgradeTask(t)
				logger.Error("ws bridge: pending upgrade stream failed", zap.Error(err))
			} else {
				now := time.Now()
				t.Status = string(UpgradeStatusSending)
				t.UpdatedAt = now
				_ = UpdateAgentUpgradeTask(t)
			}
		}(task, ver)
		break // only push one at a time
	}
}

const streamChunkSize = 64 * 1024

func streamBinaryToBridge(b *agentWSBridge, ver *AgentVersion) error {
	payload, _ := json.Marshal(map[string]interface{}{
		"version":   ver.Version,
		"sha256":    ver.SHA256,
		"file_size": ver.FileSize,
	})
	if err := b.writeJSON(WSEnvelope{Type: "agent_update", Payload: payload}); err != nil {
		return fmt.Errorf("send agent_update header: %w", err)
	}

	f, err := os.Open(ver.FilePath)
	if err != nil {
		return fmt.Errorf("open binary %s: %w", ver.FilePath, err)
	}
	defer f.Close()

	buf := make([]byte, streamChunkSize)
	for {
		n, readErr := f.Read(buf)
		if n > 0 {
			if writeErr := b.writeBinary(buf[:n]); writeErr != nil {
				return fmt.Errorf("write binary chunk: %w", writeErr)
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return fmt.Errorf("read binary: %w", readErr)
		}
	}

	if err := b.writeJSON(WSEnvelope{Type: "agent_update_done"}); err != nil {
		return fmt.Errorf("send agent_update_done: %w", err)
	}

	logger.Info("ws bridge: binary streamed to agent",
		zap.String("agent_id", b.agent.AgentID),
		zap.String("version", ver.Version),
		zap.Int64("size", ver.FileSize))
	return nil
}

// StreamBinaryToAgent sends an agent version binary to a connected agent via WS.
func StreamBinaryToAgent(agentID string, ver *AgentVersion) error {
	val, ok := agentWSRegistry.Load(agentID)
	if !ok {
		return fmt.Errorf("agent %s not connected", agentID)
	}
	bridge := val.(*agentWSBridge)
	return streamBinaryToBridge(bridge, ver)
}

// IsAgentWSConnected checks if an agent is currently connected via WS.
func IsAgentWSConnected(agentID string) bool {
	_, ok := agentWSRegistry.Load(agentID)
	return ok
}
