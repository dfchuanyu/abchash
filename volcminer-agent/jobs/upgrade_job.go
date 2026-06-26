package jobs

import (
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"volcminer-agent/config"
	"volcminer-agent/minerapi"
	"volcminer-agent/reporter"
	"volcminer-agent/utils"

	"go.uber.org/zap"
)

type UpgradeJobMessage struct {
	IPs          string `json:"ips"`
	FarmCode     string `json:"farm_code"`
	Brand        string `json:"brand"`
	Username     string `json:"username,omitempty"`
	Password     string `json:"password,omitempty"`
	AuthType     string `json:"auth_type,omitempty"`
	ForceUpgrade bool   `json:"force_upgrade"`
	Category     string `json:"category"`
	Algo         string `json:"algo"`
	StrategyData string `json:"strategy_data"`
	Code         string `json:"code"`
	FileURL      string `json:"file_url"`
	Version      string `json:"version"`
	FileCheckSum string `json:"file_check_sum"`
	ContentType  string `json:"content_type,omitempty"` // "json" for JSON body, empty or "form" for form-encoded
}

func expandIPs(raw string) []string {
	if raw == "" {
		return nil
	}
	if strings.ContainsAny(raw, ";,-") {
		return utils.ParseIPList(raw)
	}
	return []string{raw}
}

func handleUpgradeJob(body []byte) error {
	var msg UpgradeJobMessage
	if err := json.Unmarshal(body, &msg); err != nil {
		return fmt.Errorf("unmarshal upgrade job: %w", err)
	}

	ips := expandIPs(msg.IPs)
	config.Logger.Info("upgrade job received",
		zap.String("category", msg.Category),
		zap.String("ips_raw", msg.IPs),
		zap.Int("ip_count", len(ips)),
		zap.String("farm_code", msg.FarmCode),
	)

	if len(ips) == 0 {
		config.Logger.Warn("no valid IPs in upgrade job")
		return nil
	}

	for _, ip := range ips {
		var err error
		switch msg.Category {
		case "minerconf":
			err = handleMinerConfJobSingle(msg, ip)
		case "rootfs":
			err = handleRootfsJobSingle(msg, ip)
		case "bit":
			err = handleBitJobSingle(msg, ip)
		case "shutdown":
			err = handleShutdownJobSingle(msg, ip)
		case "start":
			err = handleStartJobSingle(msg, ip)
		default:
			config.Logger.Warn("unknown upgrade category", zap.String("category", msg.Category))
			return nil
		}
		if err != nil {
			config.Logger.Error("upgrade job failed for ip",
				zap.String("ip", ip),
				zap.String("category", msg.Category),
				zap.Error(err),
			)
		}
	}
	return nil
}

func handleMinerConfJobSingle(msg UpgradeJobMessage, ip string) error {
	adapter := resolveAdapter(msg.Brand)
	conf := parseStrategyData(msg.StrategyData)
	if v, ok := conf["_bb_coin_type"]; ok {
		conf["_bb_coin_type"] = strings.ToLower(v)
	}
	useJSON := msg.ContentType == "json"

	var auth *minerapi.RequestAuth
	if msg.Username != "" || msg.Password != "" {
		auth = &minerapi.RequestAuth{
			Username: msg.Username,
			Password: msg.Password,
		}
	}

	config.Logger.Info("handleMinerConfJobSingle: applying strategy",
		zap.String("ip", ip),
		zap.String("brand", msg.Brand),
		zap.String("algo", msg.Algo),
		zap.String("content_type", msg.ContentType),
		zap.String("pool1_url", conf["_bb_pool1url"]),
		zap.String("pool1_user", conf["_bb_pool1user"]),
		zap.String("coin_type", conf["_bb_coin_type"]),
		zap.Bool("has_adapter", adapter != nil),
		zap.Bool("has_auth", auth != nil),
	)

	var err error
	if useJSON {
		if auth != nil {
			err = minerapi.SetMinerConfJSONWithAuth(ip, conf, auth)
		} else if adapter != nil {
			err = adapter.SetMinerConfJSON(ip, conf)
		} else {
			err = minerapi.SetMinerConfJSON(ip, conf)
		}
	} else {
		if auth != nil {
			err = minerapi.SetMinerConfWithAuth(ip, conf, auth)
		} else if adapter != nil {
			err = adapter.SetMinerConf(ip, conf)
		} else {
			err = minerapi.SetMinerConf(ip, conf)
		}
	}

	result := reporter.TaskResult{
		FarmCode: msg.FarmCode,
		Category: "minerconf",
		IP:       ip,
		Success:  err == nil,
	}
	if err != nil {
		result.ErrorMsg = err.Error()
		config.Logger.Error("set miner conf failed", zap.String("ip", ip), zap.Error(err))
	}

	return reporter.ReportTaskResult(result)
}

func handleRootfsJobSingle(msg UpgradeJobMessage, ip string) error {
	filePath, err := downloadAndVerify(msg.FileURL, msg.FileCheckSum)
	result := reporter.TaskResult{
		FarmCode: msg.FarmCode,
		Category: "rootfs",
		IP:       ip,
	}

	if err != nil {
		result.Success = false
		result.ErrorMsg = fmt.Sprintf("download firmware: %v", err)
	} else {
		defer os.Remove(filePath)
		adapter := resolveAdapter(msg.Brand)
		if adapter != nil {
			if err := adapter.UpgradeFirmware(ip, filePath); err != nil {
				result.Success = false
				result.ErrorMsg = err.Error()
			} else {
				result.Success = true
				adapter.Reboot(ip)
			}
		} else {
			if err := minerapi.UpgradeFirmware(ip, filePath); err != nil {
				result.Success = false
				result.ErrorMsg = err.Error()
			} else {
				result.Success = true
				minerapi.Reboot(ip)
			}
		}
	}

	return reporter.ReportTaskResult(result)
}

func handleBitJobSingle(msg UpgradeJobMessage, ip string) error {
	filePath, err := downloadAndVerify(msg.FileURL, msg.FileCheckSum)
	result := reporter.TaskResult{
		FarmCode: msg.FarmCode,
		Category: "bit",
		IP:       ip,
	}

	if err != nil {
		result.Success = false
		result.ErrorMsg = fmt.Sprintf("download bit: %v", err)
	} else {
		defer os.Remove(filePath)
		adapter := resolveAdapter(msg.Brand)
		if adapter != nil {
			if err := adapter.UpgradeFirmware(ip, filePath); err != nil {
				result.Success = false
				result.ErrorMsg = err.Error()
			} else {
				result.Success = true
			}
		} else {
			if err := minerapi.UpgradeFirmware(ip, filePath); err != nil {
				result.Success = false
				result.ErrorMsg = err.Error()
			} else {
				result.Success = true
			}
		}
	}

	return reporter.ReportTaskResult(result)
}

func handleShutdownJobSingle(msg UpgradeJobMessage, ip string) error {
	adapter := resolveAdapter(msg.Brand)
	var err error
	if adapter != nil {
		err = adapter.KillMiner(ip)
	} else {
		err = minerapi.KillCgminer(ip)
	}
	result := reporter.TaskResult{
		FarmCode: msg.FarmCode,
		Category: "shutdown",
		IP:       ip,
		Success:  err == nil,
	}
	if err != nil {
		result.ErrorMsg = err.Error()
	}
	return reporter.ReportTaskResult(result)
}

func handleStartJobSingle(msg UpgradeJobMessage, ip string) error {
	adapter := resolveAdapter(msg.Brand)
	var err error
	if adapter != nil {
		err = adapter.Reboot(ip)
	} else {
		err = minerapi.Reboot(ip)
	}
	result := reporter.TaskResult{
		FarmCode: msg.FarmCode,
		Category: "start",
		IP:       ip,
		Success:  err == nil,
	}
	if err != nil {
		result.ErrorMsg = err.Error()
	}
	return reporter.ReportTaskResult(result)
}

func parseStrategyData(data string) map[string]string {
	result := make(map[string]string)
	if data == "" {
		return result
	}
	vals, err := url.ParseQuery(data)
	if err == nil {
		for k, v := range vals {
			if len(v) > 0 {
				result[k] = v[0]
			}
		}
		return result
	}
	// fallback: manual parsing without URL decoding
	pairs := splitStrategyPairs(data)
	for _, pair := range pairs {
		for i := 0; i < len(pair)-1; i++ {
			if pair[i] == '=' {
				result[pair[:i]] = pair[i+1:]
				break
			}
		}
	}
	return result
}

func splitStrategyPairs(s string) []string {
	var pairs []string
	current := ""
	for _, c := range s {
		if c == '&' {
			if current != "" {
				pairs = append(pairs, current)
			}
			current = ""
		} else {
			current += string(c)
		}
	}
	if current != "" {
		pairs = append(pairs, current)
	}
	return pairs
}

func downloadAndVerify(url, checksum string) (string, error) {
	filePath, err := downloadFile(url)
	if err != nil {
		return "", err
	}

	if checksum == "" {
		return filePath, nil
	}

	actual, err := fileChecksum(filePath, checksum)
	if err != nil {
		os.Remove(filePath)
		return "", fmt.Errorf("compute checksum: %w", err)
	}
	if !strings.EqualFold(actual, checksum) {
		os.Remove(filePath)
		return "", fmt.Errorf("checksum mismatch: expected %s, got %s", checksum, actual)
	}

	return filePath, nil
}

func fileChecksum(path, hint string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	// Use SHA256 by default; fall back to MD5 if hint looks like MD5 (32 hex chars)
	if len(hint) == 32 {
		h := md5.New()
		if _, err := io.Copy(h, f); err != nil {
			return "", err
		}
		return hex.EncodeToString(h.Sum(nil)), nil
	}

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func downloadFile(url string) (string, error) {
	if url == "" {
		return "", fmt.Errorf("empty download URL")
	}

	resp, err := http.Get(url)
	if err != nil {
		return "", fmt.Errorf("download %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download %s: HTTP %d", url, resp.StatusCode)
	}

	tmpFile, err := os.CreateTemp("", "volcminer-*"+filepath.Ext(url))
	if err != nil {
		return "", fmt.Errorf("create temp file: %w", err)
	}

	if _, err := io.Copy(tmpFile, resp.Body); err != nil {
		tmpFile.Close()
		os.Remove(tmpFile.Name())
		return "", fmt.Errorf("write temp file: %w", err)
	}
	tmpFile.Close()

	return tmpFile.Name(), nil
}
