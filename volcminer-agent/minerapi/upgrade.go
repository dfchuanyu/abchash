package minerapi

import "fmt"

// UpgradeFirmware calls upgradeV1.cgi to upload firmware and trigger upgrade.
func UpgradeFirmware(ip, filePath string) error {
	body, err := postMultipart(ip, "upgradeV1.cgi", "file", filePath)
	if err != nil {
		return fmt.Errorf("upgrade firmware %s: %w", ip, err)
	}

	var resp BaseResponse
	if err := parseJSONResponse(body, &resp); err != nil {
		return err
	}
	if resp.Code != "200" {
		return fmt.Errorf("upgrade firmware %s: code=%s msg=%s", ip, resp.Code, resp.Msg)
	}
	return nil
}

// UploadConf calls upload_confV1.cgi to import a config archive.
func UploadConf(ip, filePath string) error {
	body, err := postMultipart(ip, "upload_confV1.cgi", "file", filePath)
	if err != nil {
		return fmt.Errorf("upload conf %s: %w", ip, err)
	}

	var resp BaseResponse
	if err := parseJSONResponse(body, &resp); err != nil {
		return err
	}
	if resp.Code != "200" {
		return fmt.Errorf("upload conf %s: code=%s msg=%s", ip, resp.Code, resp.Msg)
	}
	return nil
}
