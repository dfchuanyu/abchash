package farm

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"cloud-platform/backend/internal/shared/db"
	"cloud-platform/backend/internal/shared/logger"
	"cloud-platform/backend/internal/shared/mailer"

	"go.uber.org/zap"
)

// EvaluateAlerts runs all enabled alert rules against current miner/agent states.
// Called periodically by cron.
func EvaluateAlerts() error {
	rules, err := GetEnabledAlertRules()
	if err != nil {
		return fmt.Errorf("load alert rules: %w", err)
	}

	for _, rule := range rules {
		switch AlertRuleType(rule.Type) {
		case AlertTypeHashrateDrop:
			evaluateHashrateDrop(rule)
		case AlertTypeTempHigh:
			evaluateTempHigh(rule)
		case AlertTypeMinerOffline:
			evaluateMinerOffline(rule)
		case AlertTypeFanAbnormal:
			evaluateFanAbnormal(rule)
		case AlertTypeAgentOffline:
			evaluateAgentOffline(rule)
		case AlertTypeMinerError:
			evaluateMinerError(rule)
		}
	}
	return nil
}

func evaluateHashrateDrop(rule *AlertRule) {
	cond := parseCondition(rule.Condition)
	threshold := cond.Threshold
	if threshold <= 0 {
		return
	}

	miners := loadMinersForRule(rule)
	for _, m := range miners {
		if m.GHsAv < threshold && m.GHsAv >= 0 && m.HeartbeatTime != nil {
			if time.Since(*m.HeartbeatTime) < 20*time.Minute {
				triggerMinerAlert(rule, m, fmt.Sprintf(
					"矿机 %s (IP: %s) 算力 %.2f GH/s 低于阈值 %.2f GH/s",
					m.Hostname, m.IP, m.GHsAv, threshold,
				), map[string]interface{}{
					"current_ghsav": m.GHsAv,
					"threshold":     threshold,
				})
			}
		} else if m.GHsAv >= threshold {
			ResolveAlertsForMiner(m.ID, string(AlertTypeHashrateDrop))
		}
	}
}

func evaluateTempHigh(rule *AlertRule) {
	cond := parseCondition(rule.Condition)
	threshold := cond.Threshold
	if threshold <= 0 {
		threshold = 85
	}

	miners := loadMinersForRule(rule)
	for _, m := range miners {
		if m.ChainInfo == "" {
			continue
		}
		maxTemp := extractMaxTemp(m.ChainInfo)
		if maxTemp > threshold {
			triggerMinerAlert(rule, m, fmt.Sprintf(
				"矿机 %s (IP: %s) 温度 %.1f°C 超过阈值 %.1f°C",
				m.Hostname, m.IP, maxTemp, threshold,
			), map[string]interface{}{
				"max_temp":  maxTemp,
				"threshold": threshold,
			})
		} else if maxTemp > 0 {
			ResolveAlertsForMiner(m.ID, string(AlertTypeTempHigh))
		}
	}
}

func evaluateMinerOffline(rule *AlertRule) {
	cond := parseCondition(rule.Condition)
	durationMinutes := cond.Duration
	if durationMinutes <= 0 {
		durationMinutes = 15
	}
	cutoff := time.Now().Add(-time.Duration(durationMinutes) * time.Minute)

	miners := loadMinersForRule(rule)
	for _, m := range miners {
		if m.Status != string(MinerResourceBound) {
			continue
		}
		if m.HeartbeatTime != nil && m.HeartbeatTime.Before(cutoff) {
			triggerMinerAlert(rule, m, fmt.Sprintf(
				"矿机 %s (IP: %s) 已离线超过 %d 分钟",
				m.Hostname, m.IP, durationMinutes,
			), map[string]interface{}{
				"last_heartbeat": m.HeartbeatTime,
				"duration_min":   durationMinutes,
			})
		}
	}
}

func evaluateFanAbnormal(rule *AlertRule) {
	cond := parseCondition(rule.Condition)
	minSpeed := cond.Threshold
	if minSpeed <= 0 {
		minSpeed = 1000
	}

	miners := loadMinersForRule(rule)
	for _, m := range miners {
		if m.FanInfo == "" {
			continue
		}
		fans := parseFanSpeeds(m.FanInfo)
		for i, speed := range fans {
			if speed < minSpeed && speed >= 0 {
				triggerMinerAlert(rule, m, fmt.Sprintf(
					"矿机 %s (IP: %s) 风扇%d 转速 %.0f RPM 低于阈值 %.0f RPM",
					m.Hostname, m.IP, i+1, speed, minSpeed,
				), map[string]interface{}{
					"fan_index": i + 1,
					"fan_speed": speed,
					"threshold": minSpeed,
				})
				break
			}
		}
	}
}

func evaluateAgentOffline(rule *AlertRule) {
	cond := parseCondition(rule.Condition)
	durationMinutes := cond.Duration
	if durationMinutes <= 0 {
		durationMinutes = 5
	}
	cutoff := time.Now().Add(-time.Duration(durationMinutes) * time.Minute)

	agents, _ := GetAllAgents(string(AgentStatusOnline), "")
	for _, a := range agents {
		if a.LastHeartbeat != nil && a.LastHeartbeat.Before(cutoff) {
			existing, _ := GetRecentAlertByRuleAndAgent(rule.ID, a.AgentID, rule.Cooldown)
			if existing != nil {
				continue
			}

			record := &AlertRecord{
				RuleID:    rule.ID,
				RuleName:  rule.Name,
				AlertType: rule.Type,
				Severity:  rule.Severity,
				AgentID:   a.AgentID,
				Message: fmt.Sprintf(
					"Agent %s (IP: %s) 已离线超过 %d 分钟",
					a.AgentID, a.IP, durationMinutes,
				),
				Status: string(AlertStatusActive),
			}
			detailJSON, _ := json.Marshal(map[string]interface{}{
				"last_heartbeat": a.LastHeartbeat,
				"duration_min":   durationMinutes,
				"agent_ip":       a.IP,
			})
			record.Detail = string(detailJSON)

			if err := CreateAlertRecord(record); err != nil {
				logger.Error("create agent alert failed", zap.Error(err))
				continue
			}
			dispatchNotification(rule, record)
		}
	}
}

func evaluateMinerError(rule *AlertRule) {
	miners := loadMinersForRule(rule)
	for _, m := range miners {
		if m.ErrorCode > 0 {
			triggerMinerAlert(rule, m, fmt.Sprintf(
				"矿机 %s (IP: %s) 报告错误码: %d",
				m.Hostname, m.IP, m.ErrorCode,
			), map[string]interface{}{
				"error_code": m.ErrorCode,
			})
		} else {
			ResolveAlertsForMiner(m.ID, string(AlertTypeMinerError))
		}
	}
}

// ===== Helper functions =====

func loadMinersForRule(rule *AlertRule) []*MinerResource {
	var miners []*MinerResource
	session := db.Engine().NewSession()
	if rule.FarmID > 0 {
		session = session.Where("farm_id = ?", rule.FarmID)
	}
	session.Where("status IN (?, ?)", string(MinerResourceBound), string(MinerResourceUpgrade))
	_ = session.Find(&miners)
	return miners
}

func triggerMinerAlert(rule *AlertRule, miner *MinerResource, message string, detailMap map[string]interface{}) {
	existing, _ := GetRecentAlertByRuleAndMiner(rule.ID, miner.ID, rule.Cooldown)
	if existing != nil {
		return
	}

	record := &AlertRecord{
		RuleID:          rule.ID,
		RuleName:        rule.Name,
		AlertType:       rule.Type,
		Severity:        rule.Severity,
		FarmID:          miner.FarmID,
		MinerResourceID: miner.ID,
		MinerIP:         miner.IP,
		Message:         message,
		Status:          string(AlertStatusActive),
	}
	detailJSON, _ := json.Marshal(detailMap)
	record.Detail = string(detailJSON)

	if err := CreateAlertRecord(record); err != nil {
		logger.Error("create miner alert failed", zap.Error(err), zap.String("ip", miner.IP))
		return
	}
	dispatchNotification(rule, record)
}

func dispatchNotification(rule *AlertRule, record *AlertRecord) {
	now := time.Now()
	record.NotifiedAt = &now
	_ = UpdateAlertRecord(record)

	if rule.NotifyEmails != "" {
		go sendAlertEmail(rule, record)
	}
	if rule.WebhookURL != "" {
		go sendAlertWebhook(rule, record)
	}
}

func sendAlertEmail(rule *AlertRule, record *AlertRecord) {
	emails := strings.Split(rule.NotifyEmails, ",")
	severityLabel := map[string]string{
		"info":     "📋 信息",
		"warning":  "⚠️ 警告",
		"critical": "🚨 严重",
	}[record.Severity]
	if severityLabel == "" {
		severityLabel = record.Severity
	}

	subject := fmt.Sprintf("[%s] %s - %s", severityLabel, record.RuleName, record.AlertType)
	body := fmt.Sprintf(`
<div style="font-family: sans-serif; max-width: 600px; margin: 0 auto;">
  <h2 style="color: %s;">%s</h2>
  <p><strong>规则:</strong> %s</p>
  <p><strong>类型:</strong> %s</p>
  <p><strong>消息:</strong> %s</p>
  <p><strong>时间:</strong> %s</p>
  <hr/>
  <p style="color: #666; font-size: 12px;">此邮件由 ABCHash 矿场管理系统自动发送</p>
</div>`,
		severityColor(record.Severity),
		severityLabel,
		record.RuleName,
		record.AlertType,
		record.Message,
		record.CreatedAt.Format("2006-01-02 15:04:05"),
	)

	for _, email := range emails {
		email = strings.TrimSpace(email)
		if email == "" {
			continue
		}
		mailer.SendAsync(email, subject, body)
	}
}

func severityColor(severity string) string {
	switch severity {
	case "critical":
		return "#dc3545"
	case "warning":
		return "#ffc107"
	default:
		return "#17a2b8"
	}
}

func sendAlertWebhook(rule *AlertRule, record *AlertRecord) {
	payload, _ := json.Marshal(map[string]interface{}{
		"rule_name":  record.RuleName,
		"alert_type": record.AlertType,
		"severity":   record.Severity,
		"message":    record.Message,
		"miner_ip":   record.MinerIP,
		"agent_id":   record.AgentID,
		"detail":     record.Detail,
		"created_at": record.CreatedAt.Format(time.RFC3339),
	})

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Post(rule.WebhookURL, "application/json", bytes.NewReader(payload))
	if err != nil {
		logger.Error("webhook notification failed",
			zap.String("url", rule.WebhookURL),
			zap.Error(err),
		)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		logger.Warn("webhook returned non-2xx",
			zap.String("url", rule.WebhookURL),
			zap.Int("status", resp.StatusCode),
		)
	}
}

func parseCondition(condJSON string) AlertCondition {
	var cond AlertCondition
	if condJSON != "" {
		_ = json.Unmarshal([]byte(condJSON), &cond)
	}
	return cond
}

// extractMaxTemp parses ChainInfo JSON to find maximum chip temperature.
// ChainInfo is typically a JSON array of chain objects containing "temp" fields.
func extractMaxTemp(chainInfo string) float64 {
	var maxTemp float64

	var chains []map[string]interface{}
	if err := json.Unmarshal([]byte(chainInfo), &chains); err != nil {
		var single map[string]interface{}
		if err := json.Unmarshal([]byte(chainInfo), &single); err != nil {
			return 0
		}
		chains = []map[string]interface{}{single}
	}

	for _, chain := range chains {
		for key, val := range chain {
			if !strings.Contains(strings.ToLower(key), "temp") {
				continue
			}
			switch v := val.(type) {
			case float64:
				if v > maxTemp {
					maxTemp = v
				}
			case string:
				temps := strings.Split(v, "-")
				for _, ts := range temps {
					ts = strings.TrimSpace(ts)
					if t, err := strconv.ParseFloat(ts, 64); err == nil && t > maxTemp {
						maxTemp = t
					}
				}
			case []interface{}:
				for _, item := range v {
					switch iv := item.(type) {
					case float64:
						if iv > maxTemp {
							maxTemp = iv
						}
					case string:
						if t, err := strconv.ParseFloat(iv, 64); err == nil && t > maxTemp {
							maxTemp = t
						}
					}
				}
			}
		}
	}
	return maxTemp
}

func parseFanSpeeds(fanInfo string) []float64 {
	var speeds []float64

	var data interface{}
	if err := json.Unmarshal([]byte(fanInfo), &data); err != nil {
		return nil
	}

	switch v := data.(type) {
	case []interface{}:
		for _, item := range v {
			switch iv := item.(type) {
			case float64:
				speeds = append(speeds, iv)
			case string:
				if f, err := strconv.ParseFloat(iv, 64); err == nil {
					speeds = append(speeds, f)
				}
			}
		}
	case map[string]interface{}:
		for key, val := range v {
			if strings.Contains(strings.ToLower(key), "speed") || strings.Contains(strings.ToLower(key), "fan") {
				switch sv := val.(type) {
				case float64:
					speeds = append(speeds, sv)
				case string:
					if f, err := strconv.ParseFloat(sv, 64); err == nil {
						speeds = append(speeds, f)
					}
				}
			}
		}
	}
	return speeds
}
