package minerapi

import (
	"encoding/json"
	"fmt"
)

type networkInfoResponseRaw struct {
	Code string          `json:"code"`
	Msg  string          `json:"msg"`
	Data json.RawMessage `json:"data"`
}

func parseNetworkInfoBody(ip string, body []byte) (*NetworkInfoData, error) {
	var resp networkInfoResponseRaw
	if err := parseJSONResponse(sanitizeJSONBody(body), &resp); err != nil {
		raw, extractErr := extractDataJSONObject(body)
		if extractErr != nil {
			return nil, err
		}
		sanitized := sanitizeJSONBody(raw)
		var inner NetworkInfoData
		if err2 := json.Unmarshal(sanitized, &inner); err2 != nil {
			return nil, err
		}
		return &inner, nil
	}
	if resp.Code != "200" {
		return nil, fmt.Errorf("get network info %s: code=%s msg=%s", ip, resp.Code, resp.Msg)
	}

	var data NetworkInfoData
	if err := json.Unmarshal(resp.Data, &data); err == nil {
		return &data, nil
	}

	var dataStr string
	if err := json.Unmarshal(resp.Data, &dataStr); err == nil {
		sanitized := sanitizeJSONBody([]byte(dataStr))
		var inner NetworkInfoData
		if err2 := json.Unmarshal(sanitized, &inner); err2 == nil {
			return &inner, nil
		}
	}

	return nil, fmt.Errorf("get network info %s: unparseable data field", ip)
}

// GetNetworkInfoWithAuth calls get_network_infoV1.cgi with per-request auth.
func GetNetworkInfoWithAuth(ip string, auth *RequestAuth) (*NetworkInfoData, error) {
	body, err := getRequestWithAuth(ip, "get_network_infoV1.cgi", auth)
	if err != nil {
		return nil, fmt.Errorf("get network info %s: %w", ip, err)
	}
	return parseNetworkInfoBody(ip, body)
}

// GetNetworkInfo calls get_network_infoV1.cgi to retrieve network configuration.
func GetNetworkInfo(ip string) (*NetworkInfoData, error) {
	body, err := getRequest(ip, "get_network_infoV1.cgi")
	if err != nil {
		return nil, fmt.Errorf("get network info %s: %w", ip, err)
	}
	return parseNetworkInfoBody(ip, body)
}

// SetNetworkConf calls set_network_conf.cgi to update network configuration.
func SetNetworkConf(ip string, req SetNetworkConfRequest) error {
	data := map[string]string{
		"_bb_conf_nettype":  req.ConfNettype,
		"_bb_conf_hostname": req.ConfHostname,
	}
	if req.ConfNettype == "Static" {
		data["_bb_conf_ipaddress"] = req.ConfIpaddress
		data["_bb_conf_netmask"] = req.ConfNetmask
		data["_bb_conf_gateway"] = req.ConfGateway
		data["_bb_conf_dnsservers"] = req.ConfDnsservers
	}

	body, err := postForm(ip, "set_network_conf.cgi", data)
	if err != nil {
		return fmt.Errorf("set network conf %s: %w", ip, err)
	}

	var resp BaseResponse
	if err := parseJSONResponse(body, &resp); err != nil {
		return err
	}
	if resp.Code != "200" {
		return fmt.Errorf("set network conf %s: code=%s msg=%s", ip, resp.Code, resp.Msg)
	}
	return nil
}
