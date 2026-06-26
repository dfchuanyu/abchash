package minerapi

import "fmt"

// NetworkDiag calls network_diag.cgi to run network diagnostics.
// diagType: "ping", "traceroute", or "nslookup"
// Returns the raw text output.
func NetworkDiag(ip, diagType, targetAddr string) (string, error) {
	data := map[string]string{
		"_bb_type":      diagType,
		"_bb_ipaddress": targetAddr,
	}
	body, err := postForm(ip, "network_diag.cgi", data)
	if err != nil {
		return "", fmt.Errorf("network diag %s: %w", ip, err)
	}
	return string(body), nil
}
