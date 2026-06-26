package minerapi

import "fmt"

// SetNoNetworkRun calls set_nonetworkrun_mode.cgi to toggle no-network running mode.
// mode: "1" = enable, "0" = disable
func SetNoNetworkRun(ip, mode string) error {
	data := map[string]string{
		"_bb_nonetwork_run": mode,
	}
	body, err := postForm(ip, "set_nonetworkrun_mode.cgi", data)
	if err != nil {
		return fmt.Errorf("set no network run %s: %w", ip, err)
	}

	var resp BaseResponse
	if err := parseJSONResponse(body, &resp); err != nil {
		return err
	}
	if resp.Code != "200" {
		return fmt.Errorf("set no network run %s: code=%s msg=%s", ip, resp.Code, resp.Msg)
	}
	return nil
}

// SetSilentReboot calls get_silent_reboot.cgi (POST with param) to toggle silent reboot.
// mode: "1" = enable, "0" = disable
func SetSilentReboot(ip, mode string) error {
	data := map[string]string{
		"_bb_silent_reboot": mode,
	}
	body, err := postForm(ip, "get_silent_reboot.cgi", data)
	if err != nil {
		return fmt.Errorf("set silent reboot %s: %w", ip, err)
	}

	var resp BaseResponse
	if err := parseJSONResponse(body, &resp); err != nil {
		return err
	}
	if resp.Code != "200" {
		return fmt.Errorf("set silent reboot %s: code=%s msg=%s", ip, resp.Code, resp.Msg)
	}
	return nil
}

// GetSilentReboot calls get_silent_reboot.cgi (POST without params) to get current status.
// Returns "1" (enabled) or "0" (disabled).
func GetSilentReboot(ip string) (string, error) {
	body, err := postFormEmpty(ip, "get_silent_reboot.cgi")
	if err != nil {
		return "", fmt.Errorf("get silent reboot %s: %w", ip, err)
	}

	var resp SilentRebootResponse
	if err := parseJSONResponse(body, &resp); err != nil {
		return "", err
	}
	if resp.Code != "200" {
		return "", fmt.Errorf("get silent reboot %s: code=%s msg=%s", ip, resp.Code, resp.Msg)
	}
	return resp.Data, nil
}
