package jobs

import (
	"encoding/json"
	"fmt"

	"volcminer-agent/config"
	"volcminer-agent/minerapi"
	"volcminer-agent/reporter"

	"go.uber.org/zap"
)

type ControlJobMessage struct {
	IP       string `json:"ip"`
	FarmCode string `json:"farm_code"`
	Brand    string `json:"brand"`
	Action   string `json:"action"`
	// Action-specific parameters
	LEDType     string `json:"led_type,omitempty"`
	CurPassword string `json:"cur_password,omitempty"`
	NewPassword string `json:"new_password,omitempty"`
	DiagType    string `json:"diag_type,omitempty"`
	DiagAddress string `json:"diag_address,omitempty"`
	Mode        string `json:"mode,omitempty"`
	Filename    string `json:"filename,omitempty"`
	FilePath    string `json:"file_path,omitempty"`
}

func handleControlJob(body []byte) error {
	var msg ControlJobMessage
	if err := json.Unmarshal(body, &msg); err != nil {
		return fmt.Errorf("unmarshal control job: %w", err)
	}

	config.Logger.Info("control job received",
		zap.String("action", msg.Action),
		zap.String("ip", msg.IP),
		zap.String("brand", msg.Brand),
	)

	adapter := resolveAdapter(msg.Brand)
	if adapter == nil {
		return fmt.Errorf("no adapter for brand %q", msg.Brand)
	}

	result := reporter.TaskResult{
		FarmCode: msg.FarmCode,
		Category: msg.Action,
		IP:       msg.IP,
	}

	var err error
	var textResult string

	switch msg.Action {
	case "reboot":
		err = adapter.Reboot(msg.IP)
	case "reset":
		err = adapter.ResetConf(msg.IP)
	case "kill_cgminer":
		err = adapter.KillMiner(msg.IP)
	case "clear_refine":
		err = adapter.ClearRefine(msg.IP)
	case "sync_time":
		var t string
		t, err = adapter.SyncTime(msg.IP)
		if err == nil {
			result.Data = t
		}
	case "led":
		textResult, err = adapter.SetLED(msg.IP, msg.LEDType)
		if err == nil {
			result.Data = textResult
		}
	case "change_password":
		err = adapter.ChangePassword(msg.IP, msg.CurPassword, msg.NewPassword)
	case "backup":
		var filename string
		filename, err = adapter.CreateBackup(msg.IP)
		if err == nil {
			result.Data = filename
		}
	case "upload_conf":
		err = adapter.UploadConf(msg.IP, msg.FilePath)
	case "network_diag":
		textResult, err = adapter.NetworkDiag(msg.IP, msg.DiagType, msg.DiagAddress)
		if err == nil {
			result.Data = textResult
		}
	case "set_silent_reboot":
		err = adapter.SetSilentReboot(msg.IP, msg.Mode)
	case "set_no_network":
		err = adapter.SetNoNetworkRun(msg.IP, msg.Mode)
	case "monitor":
		textResult, err = adapter.GetMonitor(msg.IP)
		if err == nil {
			result.Data = textResult
		}
	case "kernel_log":
		textResult, err = adapter.GetKernelLog(msg.IP, msg.Filename)
		if err == nil {
			result.Data = textResult
		}
	case "log_file_list":
		textResult, err = adapter.GetLogFileList(msg.IP)
		if err == nil {
			result.Data = textResult
		}
	default:
		config.Logger.Warn("unknown control action", zap.String("action", msg.Action))
		return nil
	}

	result.Success = err == nil
	if err != nil {
		if err == minerapi.ErrNotSupported {
			result.ErrorMsg = fmt.Sprintf("action %q not supported by brand %q", msg.Action, adapter.BrandCode())
		} else {
			result.ErrorMsg = err.Error()
		}
		config.Logger.Error("control action failed",
			zap.String("action", msg.Action),
			zap.String("ip", msg.IP),
			zap.String("brand", adapter.BrandCode()),
			zap.Error(err),
		)
	}

	return reporter.ReportTaskResult(result)
}
