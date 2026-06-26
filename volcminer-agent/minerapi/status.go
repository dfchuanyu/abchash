package minerapi

import (
	"bytes"
	"encoding/json"
	"fmt"

	"volcminer-agent/config"

	"go.uber.org/zap"
)

// jsonSyntaxOffset returns the byte offset from a *json.SyntaxError, or -1.
func jsonSyntaxOffset(err error) int64 {
	if se, ok := err.(*json.SyntaxError); ok {
		return se.Offset
	}
	return -1
}

// parseMinerStatusBody parses the raw CGI response body into MinerStatusData.
// Handles both direct-object and double-encoded-string variants of the data field.
// Also handles the malformed case where the data string contains unescaped quotes,
// e.g. "data": "{ "elapsed": "23h8m2s" ... }" which makes the outer JSON invalid.
func parseMinerStatusBody(ip string, body []byte) (*MinerStatusData, error) {
	var resp MinerStatusResponse
	if err := parseJSONResponse(sanitizeJSONBody(body), &resp); err != nil {
		// Fallback: some firmware versions embed raw (unescaped) JSON inside the
		// "data" string value, making the outer JSON invalid. Extract the inner
		// JSON object directly from the raw body.
		raw, extractErr := extractDataJSONObject(body)
		if extractErr != nil {
			return nil, fmt.Errorf("parse JSON: %w", err)
		}
		fixed := fixDoublyEncodedFields(raw)
		sanitized := sanitizeJSONBody(fixed)
		var inner MinerStatusData
		if err2 := json.Unmarshal(sanitized, &inner); err2 != nil {
			offset := jsonSyntaxOffset(err2)
			ctxStart := offset - 50
			if ctxStart < 0 {
				ctxStart = 0
			}
			ctxEnd := offset + 50
			if ctxEnd > int64(len(sanitized)) {
				ctxEnd = int64(len(sanitized))
			}
			config.Logger.Warn("fallback unmarshal failed",
				zap.String("ip", ip),
				zap.Error(err2),
				zap.Int64("offset", offset),
				zap.String("ctx", string(sanitized[ctxStart:ctxEnd])),
			)
			return nil, fmt.Errorf("parse JSON: %w", err)
		}
		return &inner, nil
	}
	if resp.Code != "200" {
		return nil, fmt.Errorf("get miner status %s: code=%s", ip, resp.Code)
	}

	// Attempt 1: data is a direct JSON object.
	var data MinerStatusData
	if err := json.Unmarshal(resp.Data, &data); err == nil {
		return &data, nil
	}

	// Attempt 2: data is a JSON-encoded string containing JSON (double-encoded).
	var dataStr string
	if err := json.Unmarshal(resp.Data, &dataStr); err == nil {
		fixed := fixDoublyEncodedFields([]byte(dataStr))
		sanitized := sanitizeJSONBody(fixed)
		var inner MinerStatusData
		if err2 := json.Unmarshal(sanitized, &inner); err2 == nil {
			return &inner, nil
		}
	}

	return nil, fmt.Errorf("get miner status %s: unparseable data field", ip)
}

// extractDataJSONObject finds the JSON object that is the value of the "data"
// key in body, even when the outer JSON is malformed (unescaped quotes inside
// the data string value).
//
// Strategy: scan backwards from the end of the body to find the inner JSON's
// closing '}'. The outer firmware JSON always ends with:
//   ...INNER_JSON_CLOSE_BRACE (whitespace) " (whitespace) }
// so the last '"' in the body that is immediately preceded (ignoring whitespace)
// by '}' is the outer data-string closing quote, and the '}' before it is the
// inner JSON's closing brace.
func extractDataJSONObject(body []byte) ([]byte, error) {
	idx := bytes.Index(body, []byte(`"data"`))
	if idx < 0 {
		return nil, fmt.Errorf("no data key")
	}
	rest := body[idx+len(`"data"`):]
	braceIdx := bytes.IndexByte(rest, '{')
	if braceIdx < 0 {
		return nil, fmt.Errorf("no object after data key")
	}
	start := idx + len(`"data"`) + braceIdx

	// Scan backwards for the last '"' that is preceded (ignoring whitespace) by '}'.
	end := -1
	for i := len(body) - 1; i > start; i-- {
		if body[i] != '"' {
			continue
		}
		j := i - 1
		for j > start && isJSONWS(body[j]) {
			j--
		}
		if j >= start && body[j] == '}' {
			end = j
			break
		}
	}
	if end < start {
		return nil, fmt.Errorf("could not find inner JSON end")
	}
	return body[start : end+1], nil
}

func isJSONWS(b byte) bool {
	return b == ' ' || b == '\t' || b == '\r' || b == '\n'
}

// fixDoublyEncodedFields removes the outer string quotes from fields whose
// values are doubly-encoded JSON arrays or objects. This is needed because some
// firmware versions wrap arrays/objects in an extra pair of string quotes with
// unescaped inner quotes.
//
// Firmware returns:  "pool_dtls": "[{ "index": "0", ... }]"
// We transform to:   "pool_dtls": [{ "index": "0", ... }]
//
// Handles pool_dtls (array), chains (array), and fan (object).
func fixDoublyEncodedFields(data []byte) []byte {
	fields := []struct {
		name  string
		opens byte // '[' for arrays, '{' for objects
	}{
		{"pool_dtls", '['},
		{"chains", '['},
		{"fan", '{'},
	}
	for _, f := range fields {
		data = unwrapStringEncodedField(data, f.name, f.opens)
	}
	return data
}

// unwrapStringEncodedField finds a JSON field by name where the value is a
// string-wrapped array or object, and removes the outer string quotes.
//
//	"fieldName": "[...]"  →  "fieldName": [...]
//	"fieldName": "{...}"  →  "fieldName": {...}
func unwrapStringEncodedField(data []byte, fieldName string, openChar byte) []byte {
	closeChar := byte(']')
	if openChar == '{' {
		closeChar = '}'
	}

	target := []byte(`"` + fieldName + `"`)
	searchFrom := 0
	for searchFrom < len(data) {
		idx := bytes.Index(data[searchFrom:], target)
		if idx < 0 {
			break
		}
		idx += searchFrom
		afterKey := idx + len(target)

		// Skip optional whitespace and colon after the key.
		pos := afterKey
		for pos < len(data) && isJSONWS(data[pos]) {
			pos++
		}
		if pos >= len(data) || data[pos] != ':' {
			searchFrom = afterKey
			continue
		}
		pos++ // skip ':'
		for pos < len(data) && isJSONWS(data[pos]) {
			pos++
		}

		// Expect an opening '"' followed by the opening bracket/brace.
		if pos >= len(data) || data[pos] != '"' {
			searchFrom = afterKey
			continue
		}
		openQuote := pos
		valueStart := openQuote + 1
		if valueStart >= len(data) || data[valueStart] != openChar {
			searchFrom = afterKey
			continue
		}

		// Find the matching close bracket/brace using depth counting.
		depth := 0
		end := -1
		for i := valueStart; i < len(data); i++ {
			switch data[i] {
			case '[', '{':
				depth++
			case ']', '}':
				depth--
				if depth == 0 && data[i] == closeChar {
					end = i
				}
			}
			if end >= 0 {
				break
			}
		}
		if end < 0 {
			searchFrom = afterKey
			continue
		}

		// Expect a closing '"' immediately after.
		closeQuotePos := end + 1
		if closeQuotePos >= len(data) || data[closeQuotePos] != '"' {
			searchFrom = afterKey
			continue
		}

		// Rebuild: drop the opening '"' before the bracket and closing '"' after.
		var out []byte
		out = append(out, data[:openQuote]...)              // everything before opening "
		out = append(out, data[valueStart:closeQuotePos]...) // the raw array/object
		out = append(out, data[closeQuotePos+1:]...)         // everything after closing "
		data = out
		searchFrom = openQuote + (end - valueStart) + 1
	}
	return data
}

// GetMinerStatusWithAuth calls get_miner_statusV1.cgi with per-request auth.
func GetMinerStatusWithAuth(ip string, auth *RequestAuth) (*MinerStatusData, error) {
	body, err := getRequestWithAuth(ip, "get_miner_statusV1.cgi", auth)
	if err != nil {
		return nil, fmt.Errorf("get miner status %s: %w", ip, err)
	}

	preview := string(body)
	if len(preview) > 300 {
		preview = preview[:300]
	}
	config.Logger.Info("get_miner_statusV1.cgi raw response",
		zap.String("ip", ip),
		zap.Int("len", len(body)),
		zap.String("preview", preview),
	)

	return parseMinerStatusBody(ip, body)
}

// GetMinerStatus calls get_miner_statusV1.cgi to retrieve running status.
func GetMinerStatus(ip string) (*MinerStatusData, error) {
	body, err := getRequest(ip, "get_miner_statusV1.cgi")
	if err != nil {
		return nil, fmt.Errorf("get miner status %s: %w", ip, err)
	}

	preview := string(body)
	if len(preview) > 300 {
		preview = preview[:300]
	}
	config.Logger.Info("get_miner_statusV1.cgi raw response",
		zap.String("ip", ip),
		zap.Int("len", len(body)),
		zap.String("preview", preview),
	)

	return parseMinerStatusBody(ip, body)
}
