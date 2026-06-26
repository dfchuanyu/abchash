package app

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"cloud-platform/backend/internal/farm"
	"cloud-platform/backend/internal/modules/admin"
	"cloud-platform/backend/internal/modules/auth"
	"cloud-platform/backend/internal/modules/banner"
	"cloud-platform/backend/internal/modules/billing"
	"cloud-platform/backend/internal/modules/channel"
	"cloud-platform/backend/internal/modules/contract"
	"cloud-platform/backend/internal/modules/coupon"
	"cloud-platform/backend/internal/modules/deposit"
	"cloud-platform/backend/internal/modules/instalment"
	"cloud-platform/backend/internal/modules/kyc"
	"cloud-platform/backend/internal/modules/miner"
	"cloud-platform/backend/internal/modules/order"
	"cloud-platform/backend/internal/modules/payment"
	"cloud-platform/backend/internal/modules/profitability"
	"cloud-platform/backend/internal/modules/rental"
	"cloud-platform/backend/internal/modules/shipping"
	"cloud-platform/backend/internal/modules/site_config"
	"cloud-platform/backend/internal/modules/strategy"
	"cloud-platform/backend/internal/modules/user"
	"cloud-platform/backend/internal/modules/wallet"
	"cloud-platform/backend/internal/shared/blockchain"
	"cloud-platform/backend/internal/shared/config"
	"cloud-platform/backend/internal/shared/exchange"
	"cloud-platform/backend/internal/shared/cron"
	"cloud-platform/backend/internal/shared/db"
	"cloud-platform/backend/internal/shared/hdwallet"
	"cloud-platform/backend/internal/shared/logger"
	"cloud-platform/backend/internal/shared/mailer"
	"cloud-platform/backend/internal/shared/rabbitmq"
	"cloud-platform/backend/internal/shared/redis"
	"cloud-platform/backend/internal/shared/storage"
	"cloud-platform/backend/internal/shared/taskqueue"
	"cloud-platform/backend/internal/shared/turnstile"
	"cloud-platform/backend/internal/transport/http/router"
)

// App represents the application
type App struct {
	config *config.Config
	server *http.Server
}

// New creates a new application instance
func New() (*App, error) {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}

	// Initialize logger
	if err := logger.Init(cfg.Log); err != nil {
		return nil, fmt.Errorf("failed to init logger: %w", err)
	}

	// Initialize database
	if err := db.Init(cfg.Database); err != nil {
		return nil, fmt.Errorf("failed to init database: %w", err)
	}

	// Fix legacy daily earnings schema if needed
	if err := profitability.EnsureDailyEarningsSchema(); err != nil {
		logger.Warn(fmt.Sprintf("failed to ensure daily earnings schema: %v", err))
	}

	// Sync database tables
	if err := db.SyncTables(
		// 前台用户
		new(user.User),
		// 后台管理员
		new(admin.Admin),
		// 矿机产品
		new(miner.Miner),
		new(miner.HostedMiner),
		new(miner.DirectMiner),
		new(miner.MinerContract),
		// 租赁矿机
		new(rental.MinerRental),
		new(rental.RentalContract),
		// 电商：购物车、订单、支付、地址
		new(order.CartItem),
		new(order.Order),
		new(order.OrderItem),
		new(order.OrderPayment),
		new(order.ShippingAddress),
		// 支付方式配置
		new(payment.PaymentMethod),
		// 优惠券
		new(coupon.Coupon),
		new(coupon.UserCoupon),
		// 押金退还
		new(deposit.DepositRefundRequest),
		// KYC
		new(kyc.KYCRequest),
		// 活动优惠券
		new(coupon.ActivityCoupon),
		new(coupon.CouponEvent),
		// 账单
		new(billing.Bill),
		new(billing.UsageRecord),
		// 电费
		new(billing.ElectricityAccount),
		new(billing.ElectricityRecharge),
		new(billing.ElectricityConsumption),
		// 分销渠道
		new(channel.Channel),
		new(channel.ChannelUserLink),
		new(channel.ChannelCommission),
		// 挖矿策略/矿池/币种
		new(strategy.Coin),
		new(strategy.Pool),
		new(strategy.Strategy),
		// 站点配置
		new(site_config.SiteConfig),
		// 矿机分组
		new(contract.MinerGroup),
		new(contract.MinerGroupRelation),
		// 销售批次
		new(miner.SalesBatch),
		// 运费
		new(shipping.ShippingRule),
		new(shipping.Country),
		// 登录历史
		new(auth.LoginHistory),
		// 分期付款
		new(instalment.Instalment),
		new(instalment.InstalmentOrder),
		// 钱包
		new(wallet.Transaction),
		new(wallet.RechargeOrder),
		new(wallet.DepositAddress),
		// Banner 活动管理
		new(banner.Banner),
		// 挖矿收益（每日）
		new(profitability.DailyEarningRecord),
		// 矿场管理
		new(farm.MinerBrand),
		new(farm.Agent),
		new(farm.AgentLog),
		new(farm.Farm),
		new(farm.IpRange),
		new(farm.MinerResource),
		new(farm.MinerStatus),
		new(farm.MinerEvent),
		new(farm.MinerBit),
		new(farm.Rootfs),
		new(farm.ScanTask),
		new(farm.ScanResult),
		new(farm.ShutdownRecord),
		new(farm.CorrectIpRule),
		new(farm.MinerFreq),
		new(farm.AlertRule),
		new(farm.AlertRecord),
		new(farm.MinerGroup),
		new(farm.MinerTag),
		new(farm.MinerTagRelation),
		new(farm.RackLocation),
		new(farm.MinerRackSlot),
		new(farm.AgentFarm),
		new(farm.AgentVersion),
		new(farm.AgentUpgradeTask),
	); err != nil {
		return nil, fmt.Errorf("failed to sync tables: %w", err)
	}

	// Seed default miner brands
	if err := farm.SeedDefaultBrands(); err != nil {
		logger.Warn(fmt.Sprintf("Seed default brands: %v", err))
	}

	// Migrate legacy miner display strings to value+unit fields
	if n, err := miner.MigrateMinerUnits(); err != nil {
		logger.Warn(fmt.Sprintf("Miner unit migration: %v", err))
	} else if n > 0 {
		logger.Info(fmt.Sprintf("Miner unit migration: updated %d record(s)", n))
	}

	// Repair rental contracts missing physical miner resource assignment
	if n, err := rental.RepairMissingRentalResources(); err != nil {
		logger.Warn(fmt.Sprintf("Rental resource repair: %v", err))
	} else if n > 0 {
		logger.Info(fmt.Sprintf("Rental resource repair: assigned miners to %d contract(s)", n))
	}

	// Initialize Redis
	if err := redis.Init(cfg.Redis); err != nil {
		return nil, fmt.Errorf("failed to init redis: %w", err)
	}

	// Initialize RabbitMQ (non-fatal: log warning if unavailable)
	if err := rabbitmq.Init(cfg.RabbitMQ); err != nil {
		logger.Warn(fmt.Sprintf("RabbitMQ not available: %v (farm features disabled)", err))
	}

	// Initialize task queue
	taskqueue.Init(4)

	// Initialize mailer
	mailer.Init()

	// Initialize Cloudflare Turnstile
	turnstile.Init()

	// Initialize S3 storage
	if cfg.S3.Bucket != "" {
		if err := storage.Init(cfg.S3); err != nil {
			return nil, fmt.Errorf("failed to init S3 storage: %w", err)
		}
	}

	// Initialize blockchain providers and sweepers
	blockchain.InitProviders()
	hdwallet.InitSweepers()

	// Start Farm RabbitMQ consumers
	if err := farm.StartConsumers(); err != nil {
		logger.Warn(fmt.Sprintf("Failed to start farm consumers: %v", err))
	}

	// Register cron jobs
	cron.RegisterImmediate("daily_electricity_deduction", 24*time.Hour, billing.DailyElectricityDeduction)
	cron.Register("check_pending_payments", 2*time.Minute, order.CheckPendingPayments)
	cron.Register("instalment_payment", 24*time.Hour, instalment.InstalmentPaymentJob)
	cron.Register("check_pending_electricity", 5*time.Minute, billing.CheckPendingElectricityRecharges)
	cron.Register("expire_old_electricity_recharges", 30*time.Minute, billing.ExpireOldElectricityRecharges)
	cron.Register("check_pending_deposits", 3*time.Minute, wallet.CheckPendingDeposits)
	cron.Register("expire_old_recharge_orders", 30*time.Minute, wallet.ExpireOldOrders)
	cron.Register("sweep_confirmed_deposits", 10*time.Minute, wallet.SweepConfirmedDeposits)
	cron.Register("refresh_exchange_rates", 1*time.Minute, exchange.RefreshAllRates)
	cron.Register("fetch_network_stats", 1*time.Hour, profitability.FetchAndCacheAll)
	cron.Register("daily_miner_earnings", 24*time.Hour, profitability.GenerateDailyEarnings)
	// Contract lifecycle cron jobs
	cron.Register("expire_contracts", 1*time.Hour, contract.ExpireContracts)
	cron.Register("retry_pending_contracts", 10*time.Minute, contract.RetryPendingContracts)
	cron.Register("resume_suspended_contracts", 5*time.Minute, contract.ResumeSuspendedContracts)
	// Farm cron jobs
	cron.Register("periodic_status_scan", 3*time.Minute, farm.PeriodicStatusScan)
	cron.Register("detect_offline_miners", 5*time.Minute, func() error {
		return farm.DetectOfflineMiners(15 * time.Minute)
	})
	cron.Register("detect_offline_agents", 2*time.Minute, func() error {
		n, err := farm.DetectOfflineAgents(180)
		if err != nil {
			return err
		}
		if n > 0 {
			logger.Info(fmt.Sprintf("marked %d agent(s) as offline", n))
		}
		return nil
	})
	cron.Register("clean_old_statuses", 24*time.Hour, func() error {
		return farm.CleanOldStatuses(30)
	})
	cron.Register("clean_old_agent_logs", 24*time.Hour, func() error {
		return farm.CleanOldAgentLogs(7)
	})
	cron.Register("evaluate_alerts", 2*time.Minute, farm.EvaluateAlerts)
	cron.Register("clean_old_alerts", 24*time.Hour, func() error {
		n, err := farm.CleanOldAlertRecords(90)
		if err != nil {
			return err
		}
		if n > 0 {
			logger.Info(fmt.Sprintf("cleaned %d old alert records", n))
		}
		return nil
	})
	// Rental contract expiry
	cron.Register("expire_rental_contracts", 1*time.Hour, rental.ExpireRentalContracts)
	// Retry rental contracts that never got a miner assigned
	cron.Register("retry_unbound_rental_contracts", 10*time.Minute, rental.RetryUnboundRentalContracts)
	cron.Start()

	// Immediately refresh exchange rates on startup
	go func() {
		_ = exchange.RefreshAllRates()
	}()
	// Immediately fetch network stats on startup
	go func() {
		_ = profitability.FetchAndCacheAll()
	}()
	// Generate daily earnings on startup
	go func() {
		_ = profitability.GenerateDailyEarnings()
	}()

	// Setup router
	r := router.Setup(cfg)

	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      r,
		ReadTimeout:  time.Duration(cfg.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.Server.WriteTimeout) * time.Second,
	}

	return &App{
		config: cfg,
		server: server,
	}, nil
}

// Run starts the application
func (a *App) Run() error {
	// Start server in goroutine
	go func() {
		logger.Info(fmt.Sprintf("Server starting on port %d", a.config.Server.Port))
		if err := a.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error(fmt.Sprintf("Server error: %v", err))
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := a.server.Shutdown(ctx); err != nil {
		return fmt.Errorf("server shutdown error: %w", err)
	}

	// Close database connection
	if err := db.Close(); err != nil {
		logger.Error(fmt.Sprintf("Database close error: %v", err))
	}

	// Close Redis connection
	if err := redis.Close(); err != nil {
		logger.Error(fmt.Sprintf("Redis close error: %v", err))
	}

	// Stop cron jobs
	cron.Stop()

	// Close RabbitMQ connection
	if err := rabbitmq.Close(); err != nil {
		logger.Error(fmt.Sprintf("RabbitMQ close error: %v", err))
	}

	logger.Info("Server exited")
	return nil
}
