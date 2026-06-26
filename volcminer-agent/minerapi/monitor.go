package minerapi

import "fmt"

// GetMonitor calls monitor.cgi to retrieve system monitoring info (plain text response).
func GetMonitor(ip string) (string, error) {
	body, err := postFormEmpty(ip, "monitor.cgi")
	if err != nil {
		return "", fmt.Errorf("get monitor %s: %w", ip, err)
	}
	return string(body), nil
}

// GetLogFileList calls get_kernel_log_file_list.cgi (plain text response).
func GetLogFileList(ip string) (string, error) {
	body, err := postFormEmpty(ip, "get_kernel_log_file_list.cgi")
	if err != nil {
		return "", fmt.Errorf("get log file list %s: %w", ip, err)
	}
	return string(body), nil
}

// GetKernelLog calls get_kernel_log.cgi to retrieve log content (plain text response).
// If filename is empty, returns log_current.txt.
func GetKernelLog(ip, filename string) (string, error) {
	data := map[string]string{}
	if filename != "" {
		data["_bb_filename"] = filename
	}
	body, err := postForm(ip, "get_kernel_log.cgi", data)
	if err != nil {
		return "", fmt.Errorf("get kernel log %s: %w", ip, err)
	}
	return string(body), nil
}
