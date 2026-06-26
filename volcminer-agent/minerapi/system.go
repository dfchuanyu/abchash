package minerapi

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"volcminer-agent/config"

	"go.uber.org/zap"
)

// GetSystemInfo calls get_system_infoV1.cgi to retrieve system overview.
func GetSystemInfo(ip string) (*SystemInfoData, error) {
	return GetSystemInfoWithAuth(ip, nil)
}

// GetSystemInfoWithAuth calls get_system_infoV1.cgi with optional per-request auth.
func GetSystemInfoWithAuth(ip string, auth *RequestAuth) (*SystemInfoData, error) {
	var body []byte
	var err error
	if auth != nil {
		body, err = postFormWithAuth(ip, "get_system_infoV1.cgi", nil, auth)
	} else {
		body, err = getRequest(ip, "get_system_infoV1.cgi")
	}
	if err != nil {
		return nil, fmt.Errorf("get system info %s: %w", ip, err)
	}

	// Attempt 1: standard parse (sanitize first to handle literal newlines in strings).
	var resp SystemInfoResponse
	if err := parseJSONResponse(sanitizeJSONBody(body), &resp); err == nil {
		// Data may be a JSON object or a JSON-encoded string depending on firmware.
		var info SystemInfoData
		if jsonErr := json.Unmarshal(resp.Data, &info); jsonErr == nil {
			return &info, nil
		}
		// Data is a string containing JSON — unwrap and parse the inner content.
		var dataStr string
		if jsonErr := json.Unmarshal(resp.Data, &dataStr); jsonErr == nil {
			var inner SystemInfoData
			if jsonErr2 := json.Unmarshal(sanitizeJSONBody([]byte(dataStr)), &inner); jsonErr2 == nil {
				return &inner, nil
			}
		}
	}

	// Attempt 2: regex-based fallback for severely malformed responses.
	if data, ok := parseSystemInfoLoose(body); ok {
		config.Logger.Debug("system info: fallback parse used", zap.String("ip", ip))
		return data, nil
	}

	return nil, fmt.Errorf("get system info %s: unparseable response", ip)
}

// parseSystemInfoLoose extracts system info from non-standard miner responses.
// Some devices return JSON-like text with unescaped newlines or broken strings.
func parseSystemInfoLoose(body []byte) (*SystemInfoData, bool) {
	// Match "key":"value" pairs even if the surrounding JSON is invalid.
	re := regexp.MustCompile(`"([a-zA-Z0-9_]+)"\s*:\s*"([^"]*)"`)
	matches := re.FindAllStringSubmatch(string(body), -1)
	if len(matches) == 0 {
		return nil, false
	}

	kv := make(map[string]string, len(matches))
	for _, m := range matches {
		kv[m[1]] = cleanLooseValue(m[2])
	}

	info := &SystemInfoData{
		MinerType:               kv["minertype"],
		Nettype:                 kv["nettype"],
		Netdevice:               kv["netdevice"],
		Macaddr:                 kv["macaddr"],
		Hostname:                kv["hostname"],
		Ipaddress:               kv["ipaddress"],
		Netmask:                 kv["netmask"],
		Gateway:                 kv["gateway"],
		Dnsservers:              kv["dnsservers"],
		Curtime:                 kv["curtime"],
		Uptime:                  kv["uptime"],
		Loadaverage:             kv["loadaverage"],
		MemTotal:                kv["mem_total"],
		MemUsed:                 kv["mem_used"],
		MemFree:                 kv["mem_free"],
		MemBuffers:              kv["mem_buffers"],
		MemCached:               kv["mem_cached"],
		SystemMode:              kv["system_mode"],
		BBHwv:                   kv["bb_hwv"],
		SystemKernelVersion:     kv["system_kernel_version"],
		SystemFilesystemVersion: kv["system_filesystem_version"],
		CgminerVersion:          kv["cgminer_version"],
		MachineTime:             kv["machine_time"],
	}

	if info.MinerType == "" && info.Macaddr == "" && info.Ipaddress == "" {
		return nil, false
	}
	return info, true
}

func cleanLooseValue(v string) string {
	v = strings.ReplaceAll(v, "\\n", "")
	v = strings.ReplaceAll(v, "\\r", "")
	v = strings.ReplaceAll(v, "\\t", " ")
	return strings.TrimSpace(v)
}
// SyncTime calls sync_timeV1.cgi to synchronize device time.
func SyncTime(ip string) (string, error) {
	body, err := postFormEmpty(ip, "sync_timeV1.cgi")
	if err != nil {
		return "", fmt.Errorf("sync time %s: %w", ip, err)
	}

	var resp SyncTimeResponse
	if err := parseJSONResponse(body, &resp); err != nil {
		return "", err
	}
	if resp.Code != "200" {
		return "", fmt.Errorf("sync time %s: code=%s msg=%s", ip, resp.Code, resp.Msg)
	}
	return resp.Data, nil
}
