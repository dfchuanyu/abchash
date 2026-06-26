package db

import (
	"fmt"
	"time"

	"cloud-platform/backend/internal/shared/config"
	_ "github.com/go-sql-driver/mysql"
	"xorm.io/xorm"
	"xorm.io/xorm/log"
)

var engine *xorm.Engine

// Init initializes the database connection
func Init(cfg config.DatabaseConfig) error {
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=true&loc=Local",
		cfg.Username, cfg.Password, cfg.Host, cfg.Port, cfg.DBName,
	)

	var err error
	engine, err = xorm.NewEngine(cfg.Driver, dsn)
	if err != nil {
		return fmt.Errorf("failed to create engine: %w", err)
	}

	// Connection pool settings
	engine.SetMaxIdleConns(cfg.MaxIdle)
	engine.SetMaxOpenConns(cfg.MaxOpen)
	engine.SetConnMaxLifetime(time.Hour)

	// Enable logging in development
	engine.ShowSQL(cfg.ShowSQL)
	if cfg.ShowSQL {
		engine.Logger().SetLevel(log.LOG_DEBUG)
	} else {
		engine.Logger().SetLevel(log.LOG_WARNING)
	}

	// Test connection
	if err := engine.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	return nil
}

// SyncTables syncs table structures to database
func SyncTables(beans ...interface{}) error {
	return engine.Sync2(beans...)
}

// Engine returns the xorm engine
func Engine() *xorm.Engine {
	return engine
}

// Close closes the database connection
func Close() error {
	if engine != nil {
		return engine.Close()
	}
	return nil
}

// Transaction executes a function within a database transaction
func Transaction(fn func(*xorm.Session) error) error {
	session := engine.NewSession()
	defer session.Close()

	if err := session.Begin(); err != nil {
		return err
	}

	if err := fn(session); err != nil {
		session.Rollback()
		return err
	}

	return session.Commit()
}
