package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"volcminer-agent/bootstrap"
	"volcminer-agent/config"
	"volcminer-agent/heartbeat"
	"volcminer-agent/jobs"
	"volcminer-agent/logshipper"
	"volcminer-agent/minerapi"
	"volcminer-agent/minerapi/volcminer"
	"volcminer-agent/reporter"
	"volcminer-agent/updater"
	"volcminer-agent/utils"
	"volcminer-agent/version"

	"go.uber.org/zap"
)

func main() {
	cfgPath := flag.String("config", "config/config.yaml", "config file path")
	flag.Parse()

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		panic("load config: " + err.Error())
	}

	minLevel := config.ParseLogLevel(cfg.Log.Level)
	shipper := logshipper.New(cfg.LogShip, cfg.FarmAPIURL, cfg.AgentToken, minLevel)
	config.InitLogger(cfg.Log, shipper)
	defer func() { _ = config.Logger.Sync() }()
	config.Logger.Info("volcminer-agent version", zap.String("version", version.Version))

	// API 模式：通过 Token 向平台注册，动态获取 MQ/矿场配置
	if cfg.IsAPIMode() {
		config.Logger.Info("API mode: registering with Farm API...",
			zap.String("url", cfg.FarmAPIURL))

		for attempt := 1; ; attempt++ {
			if err := bootstrap.Register(cfg, config.Logger); err != nil {
				config.Logger.Error("register failed",
					zap.Int("attempt", attempt),
					zap.Error(err),
				)
				if attempt >= 10 {
					config.Logger.Fatal("failed to register after max retries")
				}
				time.Sleep(time.Duration(5*attempt) * time.Second)
				continue
			}
			break
		}
	} else {
		config.Logger.Info("manual mode: using config file for all settings")
	}

	// stopHB is declared here so the RestartHook closure can close it.
	stopHB := make(chan struct{})

	// gracefulDrain stops the heartbeat and waits for in-flight jobs to finish.
	// It is called both by the normal shutdown path and by the updater before
	// exec-restarting, so the agent never drops a job mid-flight on update.
	gracefulDrain := func() {
		config.Logger.Info("graceful drain: stopping heartbeat and consumers")
		close(stopHB)
		utils.CancelConsumers()
		select {
		case <-utils.WaitConsumersDone():
			config.Logger.Info("graceful drain: all consumers finished")
		case <-time.After(30 * time.Second):
			config.Logger.Warn("graceful drain: timed out after 30s")
		}
		utils.CloseMQ()
		_ = config.Logger.Sync()
	}

	updater.RestartHook = gracefulDrain
	updater.Start(cfg.Update)
	if shipper != nil {
		shipper.Start()
	}

	useWS := cfg.WSURL != ""

	if useWS {
		config.Logger.Info("volcminer-agent starting (WebSocket mode)",
			zap.String("agent_id", cfg.AgentID),
			zap.Strings("farm_codes", cfg.FarmCodes),
			zap.Int("max_concurrency", cfg.MaxConcurrency),
			zap.String("ws_url", cfg.WSURL),
		)
	} else {
		config.Logger.Info("volcminer-agent starting (AMQP mode)",
			zap.String("agent_id", cfg.AgentID),
			zap.Strings("farm_codes", cfg.FarmCodes),
			zap.Int("max_concurrency", cfg.MaxConcurrency),
			zap.String("mq", fmt.Sprintf("%s:%d", cfg.RabbitMQ.Host, cfg.RabbitMQ.Port)),
		)
	}

	minerapi.Init(cfg.Miner)
	volcminer.RegisterAdapter()

	if useWS {
		utils.SetWSMode()

		utils.WSUpdateHandler = func(tmpPath, ver, sha256sum string) {
			config.Logger.Info("ws update: received binary, applying...",
				zap.String("version", ver))

			result := map[string]string{
				"agent_id": cfg.AgentID,
				"version":  ver,
				"status":   "success",
			}
			if err := updater.ApplyFromFile(tmpPath, ver, sha256sum); err != nil {
				config.Logger.Error("ws update: apply failed", zap.Error(err))
				result["status"] = "failed"
				result["error"] = err.Error()
			}
			_ = utils.Publish("agent_upgrade_result", result)
		}

		if err := utils.InitWS(cfg.WSURL, cfg.AgentToken); err != nil {
			config.Logger.Fatal("init WebSocket bridge", zap.Error(err))
		}
	} else {
		if err := utils.InitMQ(cfg.RabbitMQ); err != nil {
			config.Logger.Fatal("init RabbitMQ", zap.Error(err))
		}
	}

	if err := reporter.Init(); err != nil {
		config.Logger.Fatal("init reporter", zap.Error(err))
	}

	if err := jobs.StartAll(cfg); err != nil {
		config.Logger.Fatal("start consumers", zap.Error(err))
	}

	go heartbeat.Start(stopHB)

	config.Logger.Info("volcminer-agent started, waiting for jobs...")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	if useWS {
		select {
		case <-quit:
			config.Logger.Info("received shutdown signal")
		case <-utils.WSClosed():
			config.Logger.Error("WebSocket reconnection exhausted (5min), exiting")
		}
	} else {
		<-quit
	}

	config.Logger.Info("volcminer-agent shutting down, waiting for in-flight jobs...")
	gracefulDrain()
	config.Logger.Info("volcminer-agent stopped")
}
