package jobs

import (
	"fmt"

	"volcminer-agent/config"
	"volcminer-agent/utils"

	"go.uber.org/zap"
)

const (
	QueueMinerUpgrade = "miner_upgrade"
	QueueMinerStatus  = "miner_status"
	QueueScanMiners   = "scan_miners"
	QueueMinerControl = "miner_control"
	QueueMinerNetwork = "miner_network"
	QueueMinerDebug   = "miner_debug"
)

func FarmQueue(base, farmCode string) string {
	return fmt.Sprintf("%s.%s", base, farmCode)
}

func StartAll(cfg *config.Config) error {
	type consumerDef struct {
		baseQueue string
		handler   func(body []byte) error
	}

	baseDefs := []consumerDef{
		{QueueMinerStatus, handleStatusJob},
		{QueueScanMiners, handleScanJob},
		{QueueMinerUpgrade, handleUpgradeJob},
		{QueueMinerControl, handleControlJob},
		{QueueMinerNetwork, handleNetworkJob},
		{QueueMinerDebug, handleDebugJob},
	}

	totalConsumers := 0

	for _, farmCode := range cfg.FarmCodes {
		qm, hasQueueMap := cfg.Queues[farmCode]

		for _, def := range baseDefs {
			var queue string
			if hasQueueMap {
				queue = resolveQueue(qm, def.baseQueue)
			}
			if queue == "" {
				queue = FarmQueue(def.baseQueue, farmCode)
			}

			if err := utils.Consume(queue, def.handler); err != nil {
				return fmt.Errorf("consume %s: %w", queue, err)
			}
			config.Logger.Info("consumer started",
				zap.String("queue", queue),
				zap.String("farm_code", farmCode),
			)
			totalConsumers++
		}
	}

	config.Logger.Info("all consumers started",
		zap.Int("farm_count", len(cfg.FarmCodes)),
		zap.Int("total_consumers", totalConsumers),
	)

	return nil
}

func resolveQueue(qm config.QueueMap, base string) string {
	switch base {
	case QueueMinerUpgrade:
		return qm.MinerUpgrade
	case QueueMinerStatus:
		return qm.MinerStatus
	case QueueScanMiners:
		return qm.ScanMiners
	case QueueMinerControl:
		return qm.MinerControl
	case QueueMinerNetwork:
		return qm.MinerNetwork
	case QueueMinerDebug:
		return qm.MinerDebug
	}
	return ""
}
