package profitability

import (
	"fmt"

	"cloud-platform/backend/internal/shared/db"
	"cloud-platform/backend/internal/shared/logger"
	"go.uber.org/zap"
	"xorm.io/xorm"
)

func EnsureDailyEarningsSchema() error {
	engine := db.Engine()
	if engine == nil {
		return nil
	}

	tables, err := engine.QueryString("SHOW TABLES LIKE 'miner_daily_earnings'")
	if err != nil {
		return err
	}
	if len(tables) == 0 {
		return nil
	}

	if err := renameColumnIfNeeded(engine, "miner_i_d", "miner_id", "bigint", "NOT NULL"); err != nil {
		return err
	}
	if err := renameColumnIfNeeded(engine, "earning_u_s_d", "earning_usd", "decimal(20,2)", "NOT NULL"); err != nil {
		return err
	}
	if err := renameColumnIfNeeded(engine, "hashrate_t_h", "hashrate_th", "decimal(20,8)", "NULL"); err != nil {
		return err
	}
	return nil
}

func renameColumnIfNeeded(engine *xorm.Engine, from string, to string, colType string, nullability string) error {
	fromExists, err := columnExists(engine, from)
	if err != nil {
		return err
	}
	if !fromExists {
		return nil
	}
	toExists, err := columnExists(engine, to)
	if err != nil {
		return err
	}
	if toExists {
		return nil
	}

	stmt := fmt.Sprintf("ALTER TABLE miner_daily_earnings CHANGE COLUMN %s %s %s %s", from, to, colType, nullability)
	if _, err := engine.Exec(stmt); err != nil {
		return err
	}
	logger.Info("renamed miner_daily_earnings column",
		zap.String("from", from),
		zap.String("to", to),
	)
	return nil
}

func columnExists(engine *xorm.Engine, column string) (bool, error) {
	rows, err := engine.QueryString(fmt.Sprintf("SHOW COLUMNS FROM miner_daily_earnings LIKE '%s'", column))
	if err != nil {
		return false, err
	}
	return len(rows) > 0, nil
}
