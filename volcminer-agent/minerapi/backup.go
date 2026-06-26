package minerapi

import "fmt"

// CreateBackup calls create_conf_backupV1.cgi to generate a config backup archive.
// Returns the backup filename (e.g. "volcminer_backup_2026-03-10_075556.tar").
func CreateBackup(ip string) (string, error) {
	body, err := postFormEmpty(ip, "create_conf_backupV1.cgi")
	if err != nil {
		return "", fmt.Errorf("create backup %s: %w", ip, err)
	}

	var resp BackupResponse
	if err := parseJSONResponse(body, &resp); err != nil {
		return "", err
	}
	if resp.Code != "200" {
		return "", fmt.Errorf("create backup %s: code=%s msg=%s", ip, resp.Code, resp.Msg)
	}
	return resp.Data, nil
}
