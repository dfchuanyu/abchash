package minerapi

import "fmt"

// Reboot calls reboot.cgi to restart the miner.
func Reboot(ip string) error {
	body, err := postFormEmpty(ip, "reboot.cgi")
	if err != nil {
		return fmt.Errorf("reboot %s: %w", ip, err)
	}
	var resp BaseResponse
	if err := parseJSONResponse(body, &resp); err != nil {
		return err
	}
	if resp.Code != "200" {
		return fmt.Errorf("reboot %s: code=%s msg=%s", ip, resp.Code, resp.Msg)
	}
	return nil
}

// KillCgminer calls kill_bmminer.cgi to kill the cgminer process.
func KillCgminer(ip string) error {
	body, err := postFormEmpty(ip, "kill_bmminer.cgi")
	if err != nil {
		return fmt.Errorf("kill cgminer %s: %w", ip, err)
	}
	var resp BaseResponse
	if err := parseJSONResponse(body, &resp); err != nil {
		return err
	}
	if resp.Code != "200" {
		return fmt.Errorf("kill cgminer %s: code=%s msg=%s", ip, resp.Code, resp.Msg)
	}
	return nil
}

// ClearRefine calls clear_refine.cgi to clear adaptive tuning.
func ClearRefine(ip string) error {
	body, err := postFormEmpty(ip, "clear_refine.cgi")
	if err != nil {
		return fmt.Errorf("clear refine %s: %w", ip, err)
	}
	var resp BaseResponse
	if err := parseJSONResponse(body, &resp); err != nil {
		return err
	}
	if resp.Code != "200" {
		return fmt.Errorf("clear refine %s: code=%s msg=%s", ip, resp.Code, resp.Msg)
	}
	return nil
}

// ResetConf calls reset_conf.cgi to restore factory defaults.
func ResetConf(ip string) error {
	body, err := postFormEmpty(ip, "reset_conf.cgi")
	if err != nil {
		return fmt.Errorf("reset conf %s: %w", ip, err)
	}
	var resp BaseResponse
	if err := parseJSONResponse(body, &resp); err != nil {
		return err
	}
	if resp.Code != "200" {
		return fmt.Errorf("reset conf %s: code=%s msg=%s", ip, resp.Code, resp.Msg)
	}
	return nil
}

// ChangePassword calls passwdV1.cgi to change the login password.
func ChangePassword(ip, curPwd, newPwd string) error {
	data := map[string]string{
		"cur_pwd": curPwd,
		"new_pwd": newPwd,
	}
	body, err := postForm(ip, "passwdV1.cgi", data)
	if err != nil {
		return fmt.Errorf("change password %s: %w", ip, err)
	}
	var resp BaseResponse
	if err := parseJSONResponse(body, &resp); err != nil {
		return err
	}
	if resp.Code != "200" {
		return fmt.Errorf("change password %s: code=%s msg=%s", ip, resp.Code, resp.Msg)
	}
	return nil
}
