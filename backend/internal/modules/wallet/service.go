package wallet

import (
	"context"
	"errors"
	"fmt"
	"time"

	"cloud-platform/backend/internal/modules/payment"
	"cloud-platform/backend/internal/modules/user"
	"cloud-platform/backend/internal/shared/blockchain"
	"cloud-platform/backend/internal/shared/hdwallet"
	"cloud-platform/backend/internal/shared/logger"
	"go.uber.org/zap"
)

type Service struct {
	repo     *Repository
	userRepo *user.Repository
}

func NewService() *Service {
	return &Service{
		repo:     NewRepository(),
		userRepo: user.NewRepository(),
	}
}

func (s *Service) GetBalance(ctx context.Context, userID int64) (float64, error) {
	u, err := s.userRepo.FindByID(ctx, userID)
	if err != nil || u == nil {
		return 0, errors.New("用户不存在")
	}
	return u.Balance, nil
}

func (s *Service) ListTransactions(ctx context.Context, userID int64, query ListTransactionsQuery) ([]*Transaction, int64, error) {
	return s.repo.ListByUser(ctx, userID, query)
}

// CreateRechargeOrder generates a unique deposit address per order.
// Flow: user selects currency+network+amount → system generates a fresh keypair → derives address → returns to user.
func (s *Service) CreateRechargeOrder(ctx context.Context, userID int64, amountUSD float64, currency, network string) (*RechargeOrder, *DepositAddress, error) {
	if amountUSD < 1 {
		return nil, nil, errors.New("最低充值金额为 $1")
	}

	rate, err := payment.GetExchangeRate(currency)
	if err != nil {
		return nil, nil, fmt.Errorf("不支持的币种: %s", currency)
	}

	// Generate a fresh keypair and derive the deposit address
	w, err := hdwallet.Generate(currency, network)
	if err != nil {
		return nil, nil, fmt.Errorf("生成充值地址失败: %w", err)
	}

	encKey, err := hdwallet.Encrypt(w.PrivateKey)
	if err != nil {
		return nil, nil, fmt.Errorf("加密私钥失败: %w", err)
	}

	cryptoAmount := payment.CalcCryptoAmount(amountUSD, rate, currency)
	orderNo := fmt.Sprintf("W%d%d", time.Now().UnixNano(), userID)

	order := &RechargeOrder{
		UserID:        userID,
		OrderNo:       orderNo,
		AmountUSD:     amountUSD,
		Currency:      currency,
		Network:       network,
		WalletAddress: w.Address,
		CryptoAmount:  cryptoAmount,
		ExchangeRate:  rate,
		Status:        string(RechargeStatusPending),
		ExpiredAt:     time.Now().Add(2 * time.Hour),
	}

	if err := s.repo.CreateRechargeOrder(ctx, order); err != nil {
		return nil, nil, errors.New("创建充值订单失败")
	}

	depositAddr := &DepositAddress{
		Source:          DepositSourceRecharge,
		RechargeOrderID: order.ID,
		Currency:        currency,
		Network:         network,
		Address:         w.Address,
		DerivationPath:  w.DerivationPath,
		DerivationIndex: w.Index,
		EncryptedKey:    encKey,
	}

	if err := s.repo.CreateDepositAddress(ctx, depositAddr); err != nil {
		return nil, nil, errors.New("保存充值地址失败")
	}

	return order, depositAddr, nil
}

// SubmitTxHash allows user to optionally submit the txhash if auto-detection hasn't triggered yet
func (s *Service) SubmitTxHash(ctx context.Context, userID int64, orderNo, txHash string) error {
	order, err := s.repo.FindRechargeOrderByNo(ctx, orderNo)
	if err != nil || order == nil {
		return errors.New("充值订单不存在")
	}
	if order.UserID != userID {
		return errors.New("无权操作此订单")
	}
	if order.Status != string(RechargeStatusPending) && order.Status != string(RechargeStatusSubmitted) {
		return errors.New("订单状态不允许提交")
	}

	order.TxHash = txHash
	order.Status = string(RechargeStatusSubmitted)
	return s.repo.UpdateRechargeOrder(ctx, order)
}

func (s *Service) ListRechargeOrders(ctx context.Context, userID int64, page, pageSize int) ([]*RechargeOrder, int64, error) {
	return s.repo.ListRechargeOrdersByUser(ctx, userID, page, pageSize)
}

// CreateDepositAddress saves a deposit address record (used by order module for HD addresses).
func (s *Service) CreateDepositAddress(ctx context.Context, addr *DepositAddress) error {
	return s.repo.CreateDepositAddress(ctx, addr)
}

func (s *Service) AdminListRechargeOrders(ctx context.Context, status string, page, pageSize int) ([]*RechargeOrder, int64, error) {
	return s.repo.AdminListRechargeOrders(ctx, status, page, pageSize)
}

func (s *Service) AdminConfirmRecharge(ctx context.Context, orderID int64) error {
	order, err := s.repo.FindRechargeOrderByID(ctx, orderID)
	if err != nil || order == nil {
		return errors.New("订单不存在")
	}
	if order.Status == string(RechargeStatusCompleted) {
		return errors.New("订单已完成")
	}

	return s.creditBalance(ctx, order)
}

func (s *Service) creditBalance(ctx context.Context, order *RechargeOrder) error {
	u, err := s.userRepo.FindByID(ctx, order.UserID)
	if err != nil || u == nil {
		return errors.New("用户不存在")
	}

	now := time.Now()
	order.Status = string(RechargeStatusCompleted)
	order.PaidAt = &now

	tx := &Transaction{
		UserID:        order.UserID,
		Type:          string(TransactionTypeDeposit),
		Amount:        order.AmountUSD,
		BalanceBefore: u.Balance,
		BalanceAfter:  u.Balance + order.AmountUSD,
		Description:   fmt.Sprintf("充值 %s %s (%s)", order.CryptoAmount, order.Currency, order.Network),
		ReferenceID:   order.TxHash,
		Status:        string(TransactionStatusCompleted),
	}

	if err := s.repo.ProcessRecharge(ctx, order, tx, order.AmountUSD); err != nil {
		return err
	}

	// Trigger async sweep after successful credit
	go s.trySweep(order)

	return nil
}

// trySweep attempts to sweep funds from the deposit address to the hot wallet.
func (s *Service) trySweep(order *RechargeOrder) {
	ctx := context.Background()
	depositAddr, err := s.repo.FindDepositAddressByOrderID(ctx, order.ID)
	if err != nil || depositAddr == nil || depositAddr.Swept {
		return
	}

	sweepAmount := depositAddr.DetectedAmount
	if sweepAmount <= 0 {
		return
	}

	txHash, err := hdwallet.SweepDeposit(
		depositAddr.EncryptedKey,
		depositAddr.Address,
		order.Currency,
		order.Network,
		sweepAmount,
	)
	if err != nil {
		logger.Warn("sweep failed, will retry in cron",
			zap.String("order_no", order.OrderNo),
			zap.Error(err))
		return
	}

	depositAddr.Swept = true
	depositAddr.SweptTxHash = txHash
	_ = s.repo.UpdateDepositAddress(ctx, depositAddr)

	logger.Info("sweep completed",
		zap.String("order_no", order.OrderNo),
		zap.String("sweep_tx", txHash))
}

func (s *Service) Deduct(ctx context.Context, userID int64, amount float64, description string) error {
	u, err := s.userRepo.FindByID(ctx, userID)
	if err != nil || u == nil {
		return errors.New("用户不存在")
	}

	if u.Balance < amount {
		return errors.New("余额不足")
	}

	tx := &Transaction{
		UserID:        userID,
		Type:          string(TransactionTypePayment),
		Amount:        -amount,
		BalanceBefore: u.Balance,
		BalanceAfter:  u.Balance - amount,
		Description:   description,
		Status:        string(TransactionStatusCompleted),
	}

	return s.repo.Deduct(ctx, userID, amount, tx)
}

// AdminListTransactions returns any user's transactions (admin view).
func (s *Service) AdminListTransactions(ctx context.Context, userID int64, txType string, page, pageSize int) ([]*Transaction, int64, error) {
	query := ListTransactionsQuery{Page: page, PageSize: pageSize, Type: txType}
	return s.repo.ListByUser(ctx, userID, query)
}

// AdminAllTransactions returns all transactions across users, optionally filtered by type.
func (s *Service) AdminAllTransactions(ctx context.Context, txType string, page, pageSize int) ([]*Transaction, int64, error) {
	return s.repo.AdminListAll(ctx, txType, page, pageSize)
}

// AdminAdjustBalance adjusts a user's wallet balance (add or deduct) with admin note.
func (s *Service) AdminAdjustBalance(ctx context.Context, userID int64, amount float64, reason string) error {
	u, err := s.userRepo.FindByID(ctx, userID)
	if err != nil || u == nil {
		return errors.New("用户不存在")
	}

	txType := string(TransactionTypeDeposit)
	if amount < 0 {
		txType = string(TransactionTypePayment)
		if u.Balance+amount < 0 {
			return errors.New("扣减后余额不能为负")
		}
	}

	tx := &Transaction{
		UserID:        userID,
		Type:          txType,
		Amount:        amount,
		BalanceBefore: u.Balance,
		BalanceAfter:  u.Balance + amount,
		Description:   fmt.Sprintf("[管理员调整] %s", reason),
		Status:        string(TransactionStatusCompleted),
	}

	return s.repo.AdjustBalance(ctx, userID, amount, tx)
}

// ===== Admin HD Wallet Management =====

type HDWalletOverview struct {
	TotalAddresses   int64              `json:"total_addresses"`
	SweptAddresses   int64              `json:"swept_addresses"`
	UnsweptAddresses int64              `json:"unswept_addresses"`
	TotalDetected    float64            `json:"total_detected"`
	TotalSwept       float64            `json:"total_swept"`
	HotWallets       map[string]string  `json:"hot_wallets"`
}

func (s *Service) AdminGetHDOverview(ctx context.Context) (*HDWalletOverview, error) {
	total, swept, err := s.repo.CountDepositAddresses(ctx)
	if err != nil {
		return nil, err
	}
	totalDetected, _ := s.repo.SumDetectedAmount(ctx)
	totalSwept, _ := s.repo.SumSweptAmount(ctx)

	hotWallets := map[string]string{
		"BTC":  hdwallet.GetHotWalletAddress("BTC", "bitcoin"),
		"ETH":  hdwallet.GetHotWalletAddress("ETH", "erc20"),
		"TRX":  hdwallet.GetHotWalletAddress("TRX", "trc20"),
	}

	return &HDWalletOverview{
		TotalAddresses:   total,
		SweptAddresses:   swept,
		UnsweptAddresses: total - swept,
		TotalDetected:    totalDetected,
		TotalSwept:       totalSwept,
		HotWallets:       hotWallets,
	}, nil
}

func (s *Service) AdminListDepositAddresses(ctx context.Context, q AdminDepositQuery) ([]*DepositAddress, int64, error) {
	if q.Page < 1 {
		q.Page = 1
	}
	if q.PageSize < 1 || q.PageSize > 100 {
		q.PageSize = 20
	}
	return s.repo.AdminListDepositAddresses(ctx, q)
}

func (s *Service) AdminSweepAddress(ctx context.Context, addrID int64) (string, error) {
	addr, err := s.repo.FindDepositAddressByID(ctx, addrID)
	if err != nil || addr == nil {
		return "", errors.New("地址不存在")
	}
	if addr.Swept {
		return "", errors.New("该地址已归集")
	}
	if addr.DetectedAmount <= 0 {
		return "", errors.New("该地址无可归集金额")
	}

	txHash, err := hdwallet.SweepDeposit(
		addr.EncryptedKey,
		addr.Address,
		addr.Currency,
		addr.Network,
		addr.DetectedAmount,
	)
	if err != nil {
		return "", fmt.Errorf("归集失败: %w", err)
	}

	addr.Swept = true
	addr.SweptTxHash = txHash
	_ = s.repo.UpdateDepositAddress(ctx, addr)

	return txHash, nil
}

// CheckPendingDeposits is a cron job that:
//  1. Scans pending orders' deposit addresses for incoming transactions (auto-detect)
//  2. Checks submitted/confirming orders' txhash for sufficient confirmations (auto-confirm)
func CheckPendingDeposits() error {
	ctx := context.Background()
	repo := NewRepository()
	svc := NewService()

	// Phase 1: Auto-detect incoming transactions on generated deposit addresses
	pendingOrders, err := repo.FindPendingOrders(ctx)
	if err != nil {
		logger.Warn("failed to query pending orders", zap.Error(err))
	}
	for _, order := range pendingOrders {
		depositAddr, err := repo.FindDepositAddressByOrderID(ctx, order.ID)
		if err != nil || depositAddr == nil {
			continue
		}

		provider, err := blockchain.GetProvider(order.Network)
		if err != nil {
			continue
		}

		txs, err := provider.GetIncomingTransactions(depositAddr.Address, order.CreatedAt.Add(-24*time.Hour))
		if err != nil {
			logger.Warn("scan deposit address failed",
				zap.String("address", depositAddr.Address),
				zap.Error(err))
			continue
		}

		for _, chainTx := range txs {
			if chainTx.Amount <= 0 {
				continue
			}
			// Detected incoming transaction
			depositAddr.DetectedTxHash = chainTx.TxHash
			depositAddr.DetectedAmount = chainTx.Amount
			_ = repo.UpdateDepositAddress(ctx, depositAddr)

			order.TxHash = chainTx.TxHash
			order.Status = string(RechargeStatusSubmitted)
			order.Confirmations = chainTx.Confirms
			_ = repo.UpdateRechargeOrder(ctx, order)

			logger.Info("auto-detected deposit",
				zap.String("order_no", order.OrderNo),
				zap.String("tx_hash", chainTx.TxHash),
				zap.Float64("amount", chainTx.Amount))
			break
		}
	}

	// Phase 2: Check confirmations for submitted/confirming orders
	submittedOrders, err := repo.FindSubmittedOrders(ctx)
	if err != nil {
		logger.Warn("failed to query submitted orders", zap.Error(err))
		return err
	}

	for _, order := range submittedOrders {
		txHash := order.TxHash
		if txHash == "" {
			continue
		}

		provider, err := blockchain.GetProvider(order.Network)
		if err != nil {
			continue
		}

		confirms, err := provider.GetConfirmations(txHash)
		if err != nil {
			logger.Warn("get confirmations failed",
				zap.String("tx_hash", txHash),
				zap.Error(err))
			continue
		}

		order.Confirmations = confirms
		required := payment.GetRequiredConfirmations(order.Currency, order.Network)

		if confirms >= required {
			if err := svc.creditBalance(ctx, order); err != nil {
				logger.Error("credit balance failed",
					zap.String("order_no", order.OrderNo),
					zap.Error(err))
			} else {
				logger.Info("recharge confirmed",
					zap.String("order_no", order.OrderNo),
					zap.Int("confirmations", confirms))
			}
		} else {
			order.Status = string(RechargeStatusConfirming)
			_ = repo.UpdateRechargeOrder(ctx, order)
		}
	}

	return nil
}

func ExpireOldOrders() error {
	ctx := context.Background()
	repo := NewRepository()
	return repo.ExpirePendingOrders(ctx)
}

// SweepConfirmedDeposits retries sweeping any unswept deposit addresses.
func SweepConfirmedDeposits() error {
	ctx := context.Background()
	repo := NewRepository()

	addrs, err := repo.FindUnsweptAddresses(ctx)
	if err != nil {
		return fmt.Errorf("query unswept addresses: %w", err)
	}

	for _, addr := range addrs {
		order, err := repo.FindRechargeOrderByID(ctx, addr.RechargeOrderID)
		if err != nil || order == nil || order.Status != string(RechargeStatusCompleted) {
			continue
		}

		txHash, err := hdwallet.SweepDeposit(
			addr.EncryptedKey,
			addr.Address,
			addr.Currency,
			addr.Network,
			addr.DetectedAmount,
		)
		if err != nil {
			logger.Warn("sweep retry failed",
				zap.Int64("deposit_addr_id", addr.ID),
				zap.Error(err))
			continue
		}

		addr.Swept = true
		addr.SweptTxHash = txHash
		_ = repo.UpdateDepositAddress(ctx, addr)

		logger.Info("sweep retry completed",
			zap.Int64("deposit_addr_id", addr.ID),
			zap.String("sweep_tx", txHash))
	}

	return nil
}
