package minerapi

import (
	"encoding/json"
	"fmt"

	"volcminer-agent/config"

	"go.uber.org/zap"
)

type minerConfResponseRaw struct {
	Code string          `json:"code"`
	Msg  string          `json:"msg"`
	Data json.RawMessage `json:"data"`
}

// fixConfDoublyEncodedFields unwraps string-encoded arrays/objects that some
// firmware versions produce in the conf response (e.g. "cfgs": "[...]").
func fixConfDoublyEncodedFields(data []byte) []byte {
	data = unwrapStringEncodedField(data, "cfgs", '[')
	data = unwrapStringEncodedField(data, "pools", '[')
	data = unwrapStringEncodedField(data, "debug", '{')
	return data
}

func parseMinerConfBody(ip string, body []byte) (*MinerConfData, error) {
	var resp minerConfResponseRaw
	if err := parseJSONResponse(sanitizeJSONBody(body), &resp); err != nil {
		raw, extractErr := extractDataJSONObject(body)
		if extractErr != nil {
			return nil, err
		}
		fixed := fixConfDoublyEncodedFields(raw)
		sanitized := sanitizeJSONBody(fixed)
		var inner MinerConfData
		if err2 := json.Unmarshal(sanitized, &inner); err2 != nil {
			config.Logger.Warn("conf fallback unmarshal failed",
				zap.String("ip", ip),
				zap.Error(err2),
				zap.Int("len", len(sanitized)),
				zap.String("preview", safePreview(sanitized, 300)),
			)
			return nil, err
		}
		return &inner, nil
	}
	if resp.Code != "200" {
		return nil, fmt.Errorf("get miner conf %s: code=%s msg=%s", ip, resp.Code, resp.Msg)
	}

	// Attempt 1: data is a direct JSON object.
	var data MinerConfData
	if err := json.Unmarshal(resp.Data, &data); err == nil {
		return &data, nil
	}

	// Attempt 2: data is a JSON-encoded string containing JSON (double-encoded).
	var dataStr string
	if err := json.Unmarshal(resp.Data, &dataStr); err == nil {
		fixed := fixConfDoublyEncodedFields([]byte(dataStr))
		sanitized := sanitizeJSONBody(fixed)
		var inner MinerConfData
		if err2 := json.Unmarshal(sanitized, &inner); err2 == nil {
			return &inner, nil
		}
	}

	return nil, fmt.Errorf("get miner conf %s: unparseable data field", ip)
}

func safePreview(data []byte, maxLen int) string {
	s := string(data)
	if len(s) > maxLen {
		return s[:maxLen]
	}
	return s
}

// GetMinerConfWithAuth calls get_miner_confV1.cgi with per-request auth.
func GetMinerConfWithAuth(ip string, auth *RequestAuth) (*MinerConfData, error) {
	body, err := getRequestWithAuth(ip, "get_miner_confV1.cgi", auth)
	if err != nil {
		config.Logger.Warn("get_miner_confV1.cgi request failed",
			zap.String("ip", ip),
			zap.Error(err),
		)
		return nil, fmt.Errorf("get miner conf %s: %w", ip, err)
	}

	preview := string(body)
	if len(preview) > 400 {
		preview = preview[:400]
	}
	config.Logger.Info("get_miner_confV1.cgi raw response",
		zap.String("ip", ip),
		zap.Int("len", len(body)),
		zap.String("preview", preview),
	)

	return parseMinerConfBody(ip, body)
}

// GetMinerConf calls get_miner_confV1.cgi to retrieve mining configuration.
func GetMinerConf(ip string) (*MinerConfData, error) {
	body, err := getRequest(ip, "get_miner_confV1.cgi")
	if err != nil {
		return nil, fmt.Errorf("get miner conf %s: %w", ip, err)
	}
	return parseMinerConfBody(ip, body)
}

// checkSetConfResponse checks the response from set_miner_conf.cgi.
// Some firmware returns JSON {"code":"200","msg":"ok"}, others return plain text
// (e.g. firmware restart logs). Following farm-agent's approach: if the HTTP
// request succeeded, treat non-JSON responses as success.
func checkSetConfResponse(ip string, body []byte) error {
	config.Logger.Info("set_miner_conf.cgi raw response",
		zap.String("ip", ip),
		zap.Int("len", len(body)),
		zap.String("preview", safePreview(body, 300)),
	)

	var resp BaseResponse
	if err := parseJSONResponse(body, &resp); err != nil {
		config.Logger.Info("set_miner_conf response is not JSON, treating as success",
			zap.String("ip", ip),
		)
		return nil
	}
	if resp.Code != "200" {
		return fmt.Errorf("set miner conf %s: code=%s msg=%s", ip, resp.Code, resp.Msg)
	}
	return nil
}

// SetMinerConf calls set_miner_conf.cgi to update mining configuration.
func SetMinerConf(ip string, conf map[string]string) error {
	body, err := postForm(ip, "set_miner_conf.cgi", conf)
	if err != nil {
		return fmt.Errorf("set miner conf %s: %w", ip, err)
	}
	return checkSetConfResponse(ip, body)
}

// SetMinerConfWithAuth calls set_miner_conf.cgi with per-request auth overrides.
func SetMinerConfWithAuth(ip string, conf map[string]string, auth *RequestAuth) error {
	body, err := postFormWithAuth(ip, "set_miner_conf.cgi", conf, auth)
	if err != nil {
		return fmt.Errorf("set miner conf %s: %w", ip, err)
	}
	return checkSetConfResponse(ip, body)
}

// SetMinerConfJSON calls set_miner_conf.cgi with a JSON body (application/json).
func SetMinerConfJSON(ip string, conf interface{}) error {
	body, err := postJSON(ip, "set_miner_conf.cgi", conf)
	if err != nil {
		return fmt.Errorf("set miner conf (json) %s: %w", ip, err)
	}
	return checkSetConfResponse(ip, body)
}

// SetMinerConfJSONWithAuth calls set_miner_conf.cgi with JSON body and per-request auth overrides.
func SetMinerConfJSONWithAuth(ip string, conf interface{}, auth *RequestAuth) error {
	body, err := postJSONWithAuth(ip, "set_miner_conf.cgi", conf, auth)
	if err != nil {
		return fmt.Errorf("set miner conf (json) %s: %w", ip, err)
	}
	return checkSetConfResponse(ip, body)
}
