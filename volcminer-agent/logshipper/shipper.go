package logshipper

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"volcminer-agent/config"

	"go.uber.org/zap/zapcore"
)

const maxMessageBytes = 2048

type LogItem struct {
	Level   string `json:"level"`
	Message string `json:"message"`
	Time    int64  `json:"time"`
}

type batchPayload struct {
	Logs []LogItem `json:"logs"`
}

// Shipper is a zapcore.Core that batches logs and ships them to the backend.
type Shipper struct {
	endpoint     string
	token        string
	minLevel     zapcore.Level
	flushEvery   time.Duration
	maxBatch     int
	maxBytes     int
	timeout      time.Duration
	queue        chan LogItem
	once         sync.Once
	baseFields   []zapcore.Field
}

// New returns a shipper core if enabled and configuration is valid.
func New(cfg config.LogShipConfig, farmAPIURL, token string, minLevel zapcore.Level) *Shipper {
	if !cfg.Enabled || farmAPIURL == "" || token == "" {
		return nil
	}
	flush := time.Duration(cfg.FlushInterval) * time.Second
	if flush <= 0 {
		flush = 5 * time.Second
	}
	maxBatch := cfg.MaxBatch
	if maxBatch <= 0 {
		maxBatch = 200
	}
	maxBytes := cfg.MaxBytes
	if maxBytes <= 0 {
		maxBytes = 256 * 1024
	}
	timeout := time.Duration(cfg.TimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 10 * time.Second
	}

	endpoint := strings.TrimRight(farmAPIURL, "/") + "/agent/logs"

	return &Shipper{
		endpoint:   endpoint,
		token:      token,
		minLevel:   minLevel,
		flushEvery: flush,
		maxBatch:   maxBatch,
		maxBytes:   maxBytes,
		timeout:    timeout,
		queue:      make(chan LogItem, maxBatch*4),
	}
}

func (s *Shipper) Start() {
	if s == nil {
		return
	}
	s.once.Do(func() {
		go s.loop()
	})
}

func (s *Shipper) Enabled(level zapcore.Level) bool {
	return level >= s.minLevel
}

func (s *Shipper) With(fields []zapcore.Field) zapcore.Core {
	next := *s
	next.baseFields = append(append([]zapcore.Field{}, s.baseFields...), fields...)
	return &next
}

func (s *Shipper) Check(entry zapcore.Entry, ce *zapcore.CheckedEntry) *zapcore.CheckedEntry {
	if s.Enabled(entry.Level) {
		return ce.AddCore(entry, s)
	}
	return ce
}

func (s *Shipper) Write(entry zapcore.Entry, fields []zapcore.Field) error {
	msg := entry.Message
	if entry.LoggerName != "" {
		msg = "[" + entry.LoggerName + "] " + msg
	}
	if len(fields) > 0 || len(s.baseFields) > 0 {
		payload := encodeFields(append(s.baseFields, fields...))
		if payload != "" {
			msg = msg + " " + payload
		}
	}
	msg = trimMessage(msg, maxMessageBytes)

	item := LogItem{
		Level:   entry.Level.String(),
		Message: msg,
		Time:    entry.Time.UnixMilli(),
	}

	select {
	case s.queue <- item:
	default:
	}
	return nil
}

func (s *Shipper) Sync() error {
	return nil
}

func (s *Shipper) loop() {
	ticker := time.NewTicker(s.flushEvery)
	defer ticker.Stop()

	batch := make([]LogItem, 0, s.maxBatch)
	batchBytes := 0

	flush := func() {
		if len(batch) == 0 {
			return
		}
		if err := s.send(batch); err != nil {
			fmt.Fprintf(os.Stderr, "log shipper error: %v\n", err)
		}
		batch = batch[:0]
		batchBytes = 0
	}

	for {
		select {
		case item := <-s.queue:
			batch = append(batch, item)
			batchBytes += len(item.Message)
			if len(batch) >= s.maxBatch || batchBytes >= s.maxBytes {
				flush()
			}
		case <-ticker.C:
			flush()
		}
	}
}

func (s *Shipper) send(items []LogItem) error {
	payload := batchPayload{Logs: items}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("POST", s.endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.token)

	client := &http.Client{Timeout: s.timeout}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body)

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("status %d", resp.StatusCode)
	}
	return nil
}

func encodeFields(fields []zapcore.Field) string {
	if len(fields) == 0 {
		return ""
	}
	enc := zapcore.NewMapObjectEncoder()
	for _, f := range fields {
		f.AddTo(enc)
	}
	if len(enc.Fields) == 0 {
		return ""
	}
	data, err := json.Marshal(enc.Fields)
	if err != nil {
		return ""
	}
	return string(data)
}

func trimMessage(msg string, maxBytes int) string {
	if maxBytes <= 0 || len(msg) <= maxBytes {
		return msg
	}
	return msg[:maxBytes]
}
