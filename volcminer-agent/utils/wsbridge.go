package utils

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"volcminer-agent/config"

	"github.com/gorilla/websocket"
	"go.uber.org/zap"
)

// WSEnvelope is the message envelope for WebSocket communication.
type WSEnvelope struct {
	Type    string          `json:"type"`
	ID      string          `json:"id,omitempty"`
	Queue   string          `json:"queue,omitempty"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

const (
	wsReconnectTimeout = 5 * time.Minute
	wsReconnectMinWait = 2 * time.Second
	wsReconnectMaxWait = 30 * time.Second
)

var (
	wsConn     *websocket.Conn
	wsConnMu   sync.RWMutex
	wsWriteMu  sync.Mutex
	wsHandlers sync.Map // queue name -> func(body []byte) error

	wsFatal      chan struct{} // closes when reconnection exhausted — agent should exit
	wsFatalOnce  sync.Once
	wsUserClose  int32 // set to 1 when CloseWS is called intentionally

	wsSavedURL   string
	wsSavedToken string

	wsSessionDone chan struct{} // closes when current read loop exits
)

// WSClosed returns a channel that closes when reconnection has been exhausted
// and the agent should exit.
func WSClosed() <-chan struct{} {
	return wsFatal
}

// InitWS connects to the backend WebSocket bridge endpoint and starts the
// watchdog that automatically reconnects on disconnect.
func InitWS(wsURL, token string) error {
	wsFatal = make(chan struct{})
	wsSavedURL = wsURL
	wsSavedToken = token

	if err := wsConnect(wsURL, token); err != nil {
		return err
	}

	return nil
}

func wsConnect(wsURL, token string) error {
	dialer := websocket.Dialer{
		TLSClientConfig:  &tls.Config{InsecureSkipVerify: true},
		HandshakeTimeout: 30 * time.Second,
	}

	headers := http.Header{}
	headers.Set("Authorization", "Bearer "+token)

	conn, _, err := dialer.Dial(wsURL, headers)
	if err != nil {
		return fmt.Errorf("ws dial: %w", err)
	}

	var env WSEnvelope
	if err := conn.ReadJSON(&env); err != nil {
		conn.Close()
		return fmt.Errorf("ws handshake read: %w", err)
	}
	if env.Type != "connected" {
		conn.Close()
		return fmt.Errorf("ws handshake: unexpected type %q", env.Type)
	}

	conn.SetPongHandler(func(string) error {
		conn.SetReadDeadline(time.Now().Add(120 * time.Second))
		return nil
	})
	conn.SetReadDeadline(time.Now().Add(120 * time.Second))

	wsConnMu.Lock()
	wsConn = conn
	wsSessionDone = make(chan struct{})
	wsConnMu.Unlock()

	config.Logger.Info("WebSocket bridge connected", zap.String("url", wsURL))

	go wsReadLoop(conn)
	go wsPingLoop(conn)

	return nil
}

// wsUpdateReceiver tracks the state of an in-progress binary update via WS.
type wsUpdateReceiver struct {
	active   bool
	version  string
	sha256   string
	fileSize int64
	tmpFile  *os.File
	received int64
}

var wsUpdater wsUpdateReceiver

// WSUpdateHandler is set by the updater package to handle completed updates.
var WSUpdateHandler func(tmpPath, version, expectedSHA256 string)

func wsReadLoop(conn *websocket.Conn) {
	sessionDone := wsSessionDone

	defer func() {
		if wsUpdater.active && wsUpdater.tmpFile != nil {
			wsUpdater.tmpFile.Close()
			_ = os.Remove(wsUpdater.tmpFile.Name())
			wsUpdater.active = false
		}
		close(sessionDone)
	}()

	for {
		msgType, data, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				config.Logger.Error("ws read error", zap.Error(err))
			}

			if atomic.LoadInt32(&wsUserClose) == 0 {
				go wsWatchdog()
			}
			return
		}

		if msgType == websocket.BinaryMessage {
			if wsUpdater.active && wsUpdater.tmpFile != nil {
				n, writeErr := wsUpdater.tmpFile.Write(data)
				if writeErr != nil {
					config.Logger.Error("ws update: write chunk failed", zap.Error(writeErr))
				}
				wsUpdater.received += int64(n)
			}
			continue
		}

		if msgType != websocket.TextMessage {
			config.Logger.Warn("ws: unexpected message type, skipping", zap.Int("type", msgType))
			continue
		}

		// Silently skip empty frames (backend may send one when encoding fails).
		if len(data) == 0 {
			continue
		}

		// TextMessage — parse as JSON envelope
		var env WSEnvelope
		if err := json.Unmarshal(data, &env); err != nil {
			preview := string(data)
			if len(preview) > 200 {
				preview = preview[:200] + "..."
			}
			config.Logger.Warn("ws: invalid json message",
				zap.Error(err),
				zap.String("preview", preview),
				zap.Int("len", len(data)),
			)
			continue
		}

		switch env.Type {
		case "agent_update":
			var meta struct {
				Version  string `json:"version"`
				SHA256   string `json:"sha256"`
				FileSize int64  `json:"file_size"`
			}
			if err := json.Unmarshal(env.Payload, &meta); err != nil {
				config.Logger.Error("ws update: invalid metadata", zap.Error(err))
				continue
			}

			tmpFile, err := os.CreateTemp("", "agent-update-*")
			if err != nil {
				config.Logger.Error("ws update: create temp file failed", zap.Error(err))
				continue
			}

			wsUpdater = wsUpdateReceiver{
				active:   true,
				version:  meta.Version,
				sha256:   meta.SHA256,
				fileSize: meta.FileSize,
				tmpFile:  tmpFile,
				received: 0,
			}
			config.Logger.Info("ws update: started receiving",
				zap.String("version", meta.Version),
				zap.Int64("file_size", meta.FileSize))

			// Extend read deadline for large file transfers
			conn.SetReadDeadline(time.Now().Add(10 * time.Minute))

		case "agent_update_done":
			if !wsUpdater.active || wsUpdater.tmpFile == nil {
				config.Logger.Warn("ws update: got done but no active update")
				continue
			}

			tmpPath := wsUpdater.tmpFile.Name()
			wsUpdater.tmpFile.Close()

			config.Logger.Info("ws update: transfer complete",
				zap.String("version", wsUpdater.version),
				zap.Int64("received", wsUpdater.received))

			version := wsUpdater.version
			sha256 := wsUpdater.sha256
			wsUpdater.active = false

			// Restore normal read deadline
			conn.SetReadDeadline(time.Now().Add(120 * time.Second))

			if WSUpdateHandler != nil {
				go WSUpdateHandler(tmpPath, version, sha256)
			} else {
				config.Logger.Warn("ws update: no update handler registered, removing temp file")
				_ = os.Remove(tmpPath)
			}

		case "task":
			h, ok := wsHandlers.Load(env.Queue)
			if !ok {
				config.Logger.Warn("ws: no handler for queue", zap.String("queue", env.Queue))
				wsWriteJSON(WSEnvelope{Type: "nack", ID: env.ID})
				continue
			}

			handler := h.(func(body []byte) error)

			consumerWG.Add(1)
			go func(envelope WSEnvelope) {
				defer consumerWG.Done()
				if err := handler(envelope.Payload); err != nil {
					config.Logger.Error("ws handler error",
						zap.String("queue", envelope.Queue), zap.Error(err))
					wsWriteJSON(WSEnvelope{Type: "nack", ID: envelope.ID})
				} else {
					wsWriteJSON(WSEnvelope{Type: "ack", ID: envelope.ID})
				}
			}(env)
		}
	}
}

// wsWatchdog handles automatic reconnection with exponential backoff.
// If reconnection does not succeed within wsReconnectTimeout, it signals
// the agent to exit.
func wsWatchdog() {
	config.Logger.Warn("WebSocket disconnected, watchdog starting reconnection",
		zap.Duration("timeout", wsReconnectTimeout))

	deadline := time.Now().Add(wsReconnectTimeout)
	wait := wsReconnectMinWait
	attempt := 0

	for {
		if time.Now().After(deadline) {
			config.Logger.Error("watchdog: reconnection timeout exceeded, exiting",
				zap.Duration("timeout", wsReconnectTimeout),
				zap.Int("attempts", attempt))
			wsFatalOnce.Do(func() { close(wsFatal) })
			return
		}

		attempt++
		config.Logger.Info("watchdog: reconnecting",
			zap.Int("attempt", attempt),
			zap.Duration("remaining", time.Until(deadline).Truncate(time.Second)))

		// Close old connection
		wsConnMu.RLock()
		old := wsConn
		wsConnMu.RUnlock()
		if old != nil {
			_ = old.Close()
		}

		err := wsConnect(wsSavedURL, wsSavedToken)
		if err == nil {
			config.Logger.Info("watchdog: reconnected successfully",
				zap.Int("attempts", attempt))
			return
		}

		config.Logger.Warn("watchdog: reconnect failed",
			zap.Int("attempt", attempt),
			zap.Error(err))

		time.Sleep(wait)
		wait = wait * 2
		if wait > wsReconnectMaxWait {
			wait = wsReconnectMaxWait
		}
	}
}

func wsPingLoop(conn *websocket.Conn) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	sessionDone := wsSessionDone

	for {
		select {
		case <-ticker.C:
			wsWriteMu.Lock()
			err := conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(5*time.Second))
			wsWriteMu.Unlock()
			if err != nil {
				return
			}
		case <-sessionDone:
			return
		}
	}
}

func wsWriteJSON(v interface{}) error {
	wsWriteMu.Lock()
	defer wsWriteMu.Unlock()
	wsConnMu.RLock()
	conn := wsConn
	wsConnMu.RUnlock()
	if conn == nil {
		return fmt.Errorf("ws: not connected")
	}
	return conn.WriteJSON(v)
}

func wsPublish(queue string, payload interface{}) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal payload: %w", err)
	}
	return wsWriteJSON(WSEnvelope{
		Type:    "publish",
		Queue:   queue,
		Payload: json.RawMessage(body),
	})
}

func wsRegisterConsumer(queue string, handler func(body []byte) error) error {
	wsHandlers.Store(queue, handler)
	config.Logger.Info("ws: registered handler", zap.String("queue", queue))
	return nil
}

// CloseWS gracefully closes the WebSocket connection (intentional shutdown).
func CloseWS() {
	atomic.StoreInt32(&wsUserClose, 1)

	wsConnMu.RLock()
	conn := wsConn
	wsConnMu.RUnlock()

	if conn != nil {
		_ = conn.WriteControl(
			websocket.CloseMessage,
			websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""),
			time.Now().Add(3*time.Second),
		)
		_ = conn.Close()
	}
}
