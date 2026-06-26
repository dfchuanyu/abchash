package farm

import (
	"encoding/json"
	"strconv"
	"strings"
)

// fillGHsFromChainInfo fills missing hashrate fields from chain_info when the
// miner firmware reports 0 for overall ghs5s/ghsav but provides per-chain rates.
//
// Expected chain_info example:
//   [{"index":"1","chain_rate":"5459.8063"}, {"index":"2","chain_rate":"5427.12"}, ...]
func fillGHsFromChainInfo(ghs5s, ghsav float64, chainInfo string) (new5s, newAv float64, changed bool) {
	new5s, newAv = ghs5s, ghsav
	if (new5s > 0 && newAv > 0) || strings.TrimSpace(chainInfo) == "" {
		return new5s, newAv, false
	}

	sum, ok := sumChainRate(chainInfo)
	if !ok || sum <= 0 {
		return new5s, newAv, false
	}

	if new5s <= 0 {
		new5s = sum
		changed = true
	}
	if newAv <= 0 {
		newAv = sum
		changed = true
	}
	return new5s, newAv, changed
}

func sumChainRate(chainInfo string) (float64, bool) {
	s := strings.TrimSpace(chainInfo)
	if s == "" {
		return 0, false
	}

	// Some agents may store a JSON-string value (quoted). Try to unwrap once.
	if len(s) > 0 && s[0] == '"' {
		var unquoted string
		if err := json.Unmarshal([]byte(s), &unquoted); err == nil {
			s = strings.TrimSpace(unquoted)
		}
	}

	type chain struct {
		ChainRate any `json:"chain_rate"`
	}
	var chains []chain
	if err := json.Unmarshal([]byte(s), &chains); err != nil {
		return 0, false
	}

	sum := 0.0
	seen := 0
	for _, c := range chains {
		r, ok := parseNumberish(c.ChainRate)
		if !ok {
			continue
		}
		sum += r
		seen++
	}

	if seen == 0 {
		return 0, false
	}
	return sum, true
}

func parseNumberish(v any) (float64, bool) {
	switch t := v.(type) {
	case float64:
		return t, true
	case string:
		s := strings.TrimSpace(t)
		if s == "" {
			return 0, false
		}
		s = strings.ReplaceAll(s, ",", "")
		if f, err := strconv.ParseFloat(s, 64); err == nil {
			return f, true
		}
		// Fallback: extract leading float token from mixed strings.
		token := make([]byte, 0, len(s))
		for i := 0; i < len(s); i++ {
			ch := s[i]
			if (ch >= '0' && ch <= '9') || ch == '.' || ch == '-' || ch == '+' || ch == 'e' || ch == 'E' {
				token = append(token, ch)
				continue
			}
			if len(token) > 0 {
				break
			}
		}
		if len(token) == 0 {
			return 0, false
		}
		f, err := strconv.ParseFloat(string(token), 64)
		if err != nil {
			return 0, false
		}
		return f, true
	default:
		return 0, false
	}
}

