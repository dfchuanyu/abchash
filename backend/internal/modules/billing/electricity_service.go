package billing

import (
	"errors"
	"fmt"
	"time"

	"cloud-platform/backend/internal/modules/coupon"
	"cloud-platform/backend/internal/modules/payment"
	"cloud-platform/backend/internal/modules/wallet"
	"cloud-platform/backend/internal/shared/blockchain"
	"cloud-platform/backend/internal/shared/db"
	"cloud-platform/backend/internal/shared/hdwallet"
	"cloud-platform/backend/internal/shared/logger"
	"go.uber.org/zap"
	"xorm.io/xorm"
)

const (
	bonusThreshold = 1000.0
	bonusRate      = 0.05
	defaultNetwork = "Ethereum (ERC20)"
)

func getElectricityRechargeExpiredAt(recharge *ElectricityRecharge) *time.Time {
	if recharge == nil {
		return nil
	}
	if recharge.ExpiredAt != nil && !recharge.ExpiredAt.IsZero() {
		return recharge.ExpiredAt
	}
	if recharge.CreatedAt.IsZero() {
		return nil
	}

	expiredAt := recharge.CreatedAt.Add(ElectricityRechargeWindow)
	return &expiredAt
}

func isElectricityRechargeExpired(recharge *ElectricityRecharge, now time.Time) bool {
	expiredAt := getElectricityRechargeExpiredAt(recharge)
	if expiredAt == nil {
		return false
	}
	return !expiredAt.After(now)
}

func syncElectricityRechargeExpiredAt(recharge *ElectricityRecharge) error {
	if recharge == nil {
		return nil
	}
	if recharge.ExpiredAt != nil && !recharge.ExpiredAt.IsZero() {
		return nil
	}
	expiredAt := getElectricityRechargeExpiredAt(recharge)
	if expiredAt == nil {
		return nil
	}
	recharge.ExpiredAt = expiredAt
	return UpdateElectricityRecharge(recharge)
}

func markElectricityRechargeExpired(recharge *ElectricityRecharge) error {
	if recharge == nil {
		return nil
	}
	if recharge.Status == string(ElectricityRechargeStatusExpired) {
		return nil
	}

	// 注意：优惠券在创建充值订单时未被核销（只在 ConfirmRechargePayment 时核销），
	// 因此过期时券仍为 available，用户可继续使用，无需额外处理。

	_, err := db.Engine().ID(recharge.ID).Cols("status", "updated_at").Update(&ElectricityRecharge{
		Status:    string(ElectricityRechargeStatusExpired),
		UpdatedAt: time.Now(),
	})
	return err
}

func electricityRechargeExpiredAtText(recharge *ElectricityRecharge) string {
	expiredAt := getElectricityRechargeExpiredAt(recharge)
	if expiredAt == nil {
		return ""
	}
	return expiredAt.Format(time.RFC3339)
}

// GetElectricityBalance 获取用户电费账户信息
func GetElectricityBalance(userID int64) (*ElectricityAccount, error) {
	return GetOrCreateElectricityAccount(userID)
}

// CreateRechargeOrder 创建充值订单并返回支付信息
func CreateRechargeOrder(userID int64, amountUSD float64, currency, network string, couponID *int64) (*payment.PaymentInfo, error) {
	if amountUSD <= 0 {
		return nil, errors.New("充值金额必须大于0")
	}

	account, err := GetOrCreateElectricityAccount(userID)
	if err != nil {
		return nil, err
	}
	_ = account

	// 优惠券校验
	var couponDiscount float64
	if couponID != nil && *couponID > 0 {
		uc, err := coupon.GetUserCouponByID(*couponID)
		if err != nil || uc == nil {
			return nil, fmt.Errorf("优惠券不存在")
		}
		if uc.UserID != userID {
			return nil, fmt.Errorf("优惠券不属于当前用户")
		}
		if uc.Status != "available" {
			return nil, fmt.Errorf("优惠券不可用")
		}
		if time.Now().After(uc.ExpiredAt) {
			return nil, fmt.Errorf("优惠券已过期")
		}
		cp, err := coupon.GetCouponByID(uc.CouponID)
		if err != nil || cp == nil {
			return nil, fmt.Errorf("优惠券模板不存在")
		}
		if cp.Type != "electricity" && cp.Type != "general" {
			return nil, fmt.Errorf("此优惠券不支持充电费")
		}
		if cp.MinSpend > 0 && amountUSD < cp.MinSpend {
			return nil, fmt.Errorf("充值金额不满足优惠券最低使用金额 $%.2f", cp.MinSpend)
		}
		couponDiscount = cp.Amount
	}

	// 实际支付金额 = 充值金额 - 优惠券抵扣
	payAmount := amountUSD - couponDiscount
	if payAmount <= 0 {
		return nil, fmt.Errorf("优惠券抵扣后支付金额必须大于0")
	}

	bonusDesc := ""
	var bonusAmt float64
	actualAmount := amountUSD
	if amountUSD >= bonusThreshold {
		bonusAmt = amountUSD * bonusRate
		actualAmount += bonusAmt
		bonusDesc = fmt.Sprintf("+%.0f%%", bonusRate*100)
	}

	exchangeRate, err := payment.GetExchangeRate(currency)
	if err != nil {
		return nil, fmt.Errorf("获取汇率失败: %w", err)
	}

	cryptoAmount := payment.CalcCryptoAmount(payAmount, exchangeRate, currency)

	w, err := hdwallet.Generate(currency, network)
	if err != nil {
		return nil, fmt.Errorf("生成收款地址失败: %w", err)
	}

	encKey, err := hdwallet.Encrypt(w.PrivateKey)
	if err != nil {
		return nil, fmt.Errorf("加密私钥失败: %w", err)
	}

	orderNo := fmt.Sprintf("ER%d%d", time.Now().UnixNano()/1000000, userID)
	expireTime := time.Now().Add(ElectricityRechargeWindow)

	recharge := &ElectricityRecharge{
		UserID:        userID,
		OrderNo:       orderNo,
		Amount:        amountUSD,
		Discount:      bonusDesc,
		BonusAmount:   bonusAmt,
		CouponID:      couponID,
		CouponDiscount: couponDiscount,
		ActualAmount:  actualAmount,
		BalanceAfter:  0,
		PaymentMethod: currency,
		Network:       network,
		WalletAddress: w.Address,
		EncryptedKey:  encKey,
		CryptoAmount:  cryptoAmount,
		ExchangeRate:  exchangeRate,
		Status:        string(ElectricityRechargeStatusPending),
		ExpiredAt:     &expireTime,
	}

	if err := CreateElectricityRecharge(recharge); err != nil {
		return nil, fmt.Errorf("创建充值记录失败: %w", err)
	}

	depositAddr := &wallet.DepositAddress{
		Source:          wallet.DepositSourceElectricity,
		RechargeOrderID: recharge.ID,
		Currency:        currency,
		Network:         network,
		Address:         w.Address,
		DerivationPath:  w.DerivationPath,
		DerivationIndex: w.Index,
		EncryptedKey:    encKey,
	}
	if err := createDepositAddress(depositAddr); err != nil {
		logger.Warn("save deposit address for electricity recharge failed",
			zap.String("order_no", orderNo), zap.Error(err))
	}

	return &payment.PaymentInfo{
		PaymentNo:     orderNo,
		WalletAddress: w.Address,
		Currency:      currency,
		Network:       network,
		AmountUSD:     payAmount,
		CryptoAmount:  cryptoAmount,
		ExchangeRate:  exchangeRate,
		ExpiredAt:     expireTime.Format(time.RFC3339),
	}, nil
}

// RegenerateRechargePayment 为已有的 pending 充值记录重新生成支付信息
func RegenerateRechargePayment(userID int64, orderNo string) (*payment.PaymentInfo, error) {
	recharge, err := GetElectricityRechargeByOrderNo(orderNo)
	if err != nil || recharge == nil {
		return nil, errors.New("充值记录不存在")
	}
	if recharge.UserID != userID {
		return nil, errors.New("无权操作")
	}
	if recharge.Status != "pending" {
		return nil, errors.New("该充值记录已处理")
	}
	if err := syncElectricityRechargeExpiredAt(recharge); err != nil {
		logger.Warn("sync electricity recharge expiry failed",
			zap.String("order_no", recharge.OrderNo),
			zap.Error(err))
	}
	if isElectricityRechargeExpired(recharge, time.Now()) {
		if err := markElectricityRechargeExpired(recharge); err != nil {
			logger.Warn("mark electricity recharge as expired failed",
				zap.String("order_no", recharge.OrderNo),
				zap.Error(err))
		}
		return nil, errors.New("该充值订单已超时")
	}

	if recharge.WalletAddress != "" {
		payAmt := recharge.Amount - recharge.CouponDiscount
		if payAmt < 0 {
			payAmt = 0
		}
		return &payment.PaymentInfo{
			PaymentNo:     recharge.OrderNo,
			WalletAddress: recharge.WalletAddress,
			Currency:      recharge.PaymentMethod,
			Network:       recharge.Network,
			AmountUSD:     payAmt,
			CryptoAmount:  recharge.CryptoAmount,
			ExchangeRate:  recharge.ExchangeRate,
			ExpiredAt:     electricityRechargeExpiredAtText(recharge),
		}, nil
	}

	network := recharge.Network
	if network == "" {
		network = defaultNetwork
	}
	currency := recharge.PaymentMethod
	if currency == "" {
		currency = "USDT"
	}

	exchangeRate, err := payment.GetExchangeRate(currency)
	if err != nil {
		return nil, fmt.Errorf("获取汇率失败: %w", err)
	}

	payAmt := recharge.Amount - recharge.CouponDiscount
	if payAmt <= 0 {
		return nil, fmt.Errorf("优惠券抵扣后支付金额必须大于0")
	}
	cryptoAmount := payment.CalcCryptoAmount(payAmt, exchangeRate, currency)

	w, err := hdwallet.Generate(currency, network)
	if err != nil {
		return nil, fmt.Errorf("生成收款地址失败: %w", err)
	}

	encKey, err := hdwallet.Encrypt(w.PrivateKey)
	if err != nil {
		return nil, fmt.Errorf("加密私钥失败: %w", err)
	}

	recharge.WalletAddress = w.Address
	recharge.EncryptedKey = encKey
	recharge.CryptoAmount = cryptoAmount
	recharge.ExchangeRate = exchangeRate
	recharge.Network = network
	recharge.PaymentMethod = currency
	recharge.ExpiredAt = getElectricityRechargeExpiredAt(recharge)
	if err := UpdateElectricityRecharge(recharge); err != nil {
		return nil, fmt.Errorf("更新充值记录失败: %w", err)
	}

	return &payment.PaymentInfo{
		PaymentNo:     recharge.OrderNo,
		WalletAddress: w.Address,
		Currency:      currency,
		Network:       network,
		AmountUSD:     payAmt,
		CryptoAmount:  cryptoAmount,
		ExchangeRate:  exchangeRate,
		ExpiredAt:     electricityRechargeExpiredAtText(recharge),
	}, nil
}

// CheckPendingElectricityRecharges auto-verifies pending electricity recharges on-chain.
func CheckPendingElectricityRecharges() error {
	var recharges []*ElectricityRecharge
	now := time.Now()
	err := db.Engine().Where("status = ?", "pending").
		Where("wallet_address != ''").
		Find(&recharges)
	if err != nil {
		return err
	}

	for _, r := range recharges {
		if err := syncElectricityRechargeExpiredAt(r); err != nil {
			logger.Warn("sync electricity recharge expiry failed",
				zap.String("order_no", r.OrderNo),
				zap.Error(err))
		}
		if isElectricityRechargeExpired(r, now) {
			if err := markElectricityRechargeExpired(r); err != nil {
				logger.Warn("auto expire electricity recharge failed",
					zap.String("order_no", r.OrderNo),
					zap.Error(err))
			}
			continue
		}
		if r.WalletAddress == "" || r.Network == "" {
			continue
		}

		provider, err := blockchain.GetProvider(r.Network)
		if err != nil {
			continue
		}

		// If user already submitted a tx hash, verify it
		if r.TxHash != "" {
			confirms, err := provider.GetConfirmations(r.TxHash)
			if err != nil {
				continue
			}
			r.Confirmations = confirms
			_ = UpdateElectricityRecharge(r)

			required := payment.GetRequiredConfirmations("USDT", r.Network)
			if confirms >= required {
				if err := ConfirmRechargePayment(r.ID); err != nil {
					logger.Error("auto-confirm electricity recharge failed",
						zap.Int64("id", r.ID), zap.Error(err))
				} else {
					logger.Info("electricity recharge auto-confirmed",
						zap.String("order_no", r.OrderNo), zap.Int("confirmations", confirms))
				}
			}
			continue
		}

		// Scan wallet for matching transaction
		since := r.CreatedAt.Add(-1 * time.Minute)
		txs, err := provider.GetIncomingTransactions(r.WalletAddress, since)
		if err != nil {
			continue
		}

		var expectedAmount float64
		if r.CryptoAmount != "" {
			fmt.Sscanf(r.CryptoAmount, "%f", &expectedAmount)
		}

		for _, tx := range txs {
			if blockchain.AmountMatches(expectedAmount, tx.Amount, "USDT") {
				r.TxHash = tx.TxHash
				r.Confirmations = tx.Confirms
				_ = UpdateElectricityRecharge(r)

				required := payment.GetRequiredConfirmations("USDT", r.Network)
				if tx.Confirms >= required {
					if err := ConfirmRechargePayment(r.ID); err != nil {
						logger.Error("auto-confirm from scan failed",
							zap.Int64("id", r.ID), zap.Error(err))
					} else {
						logger.Info("electricity recharge confirmed from scan",
							zap.String("order_no", r.OrderNo), zap.String("tx", tx.TxHash))
					}
				}
				break
			}
		}
	}
	return nil
}

// ConfirmRechargePayment 管理端确认充值到账
func ConfirmRechargePayment(rechargeID int64) error {
	recharge, err := GetElectricityRechargeByID(rechargeID)
	if err != nil {
		return err
	}
	if recharge == nil {
		return errors.New("充值记录不存在")
	}
	if recharge.Status != "pending" {
		return errors.New("该充值记录已处理")
	}
	if isElectricityRechargeExpired(recharge, time.Now()) {
		if err := markElectricityRechargeExpired(recharge); err != nil {
			logger.Warn("mark expired electricity recharge failed",
				zap.Int64("id", recharge.ID),
				zap.Error(err))
		}
		return errors.New("该充值记录已超时")
	}

	err = db.Transaction(func(session *xorm.Session) error {
		now := time.Now()
		account, err := GetOrCreateElectricityAccount(recharge.UserID)
		if err != nil {
			return err
		}

		account.Balance += recharge.ActualAmount
		account.TotalRecharge += recharge.ActualAmount

		recharge.Status = "completed"
		recharge.PaidAt = &now
		recharge.BalanceAfter = account.Balance

		if _, err := session.ID(account.ID).Cols("balance", "total_recharge", "updated_at").Update(account); err != nil {
			return err
		}
		if _, err := session.ID(recharge.ID).AllCols().Update(recharge); err != nil {
			return err
		}

		// 核销优惠券
		if recharge.CouponID != nil && *recharge.CouponID > 0 {
			uc, err := coupon.GetUserCouponByID(*recharge.CouponID)
			if err == nil && uc != nil && uc.Status == "available" {
				uc.Status = "used"
				uc.UsedAt = &now
				_ = coupon.UpdateUserCoupon(uc)
			}
		}

		return nil
	})
	if err != nil {
		return err
	}

	go trySweepElectricity(recharge)
	return nil
}

func ExpireOldElectricityRecharges() error {
	recharges, err := ListPendingElectricityRecharges()
	if err != nil {
		return err
	}

	now := time.Now()
	for _, r := range recharges {
		if err := syncElectricityRechargeExpiredAt(r); err != nil {
			logger.Warn("sync electricity recharge expiry failed",
				zap.String("order_no", r.OrderNo),
				zap.Error(err))
		}
		if isElectricityRechargeExpired(r, now) {
			if err := markElectricityRechargeExpired(r); err != nil {
				logger.Warn("expire electricity recharge failed",
					zap.String("order_no", r.OrderNo),
					zap.Error(err))
			}
		}
	}

	return nil
}

func createDepositAddress(addr *wallet.DepositAddress) error {
	_, err := db.Engine().Insert(addr)
	return err
}

// CreditRecharge credits an electricity recharge from a paid order item.
// Called when an order with hosting_fee items is confirmed, bypassing the
// crypto deposit flow — the payment was already handled at the order level.
func CreditRecharge(userID int64, amount float64, orderID int64) error {
	account, err := GetOrCreateElectricityAccount(userID)
	if err != nil {
		return err
	}

	orderNo := fmt.Sprintf("ER%d%d", time.Now().UnixNano()/1000000, userID)
	now := time.Now()

	recharge := &ElectricityRecharge{
		UserID:       userID,
		OrderNo:      orderNo,
		Amount:       amount,
		ActualAmount: amount,
		Status:       string(ElectricityRechargeStatusCompleted),
		PaidAt:       &now,
	}

	err = db.Transaction(func(session *xorm.Session) error {
		account.Balance += amount
		account.TotalRecharge += amount

		recharge.BalanceAfter = account.Balance

		if _, err := session.ID(account.ID).Cols("balance", "total_recharge", "updated_at").Update(account); err != nil {
			return err
		}
		if _, err := session.Insert(recharge); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return err
	}

	desc := fmt.Sprintf("订单购机电费充值 订单#%d", orderID)
	ledger := &wallet.Transaction{
		UserID:        userID,
		Type:          string(wallet.TransactionTypeElectricity),
		Amount:        amount,
		BalanceBefore: account.Balance - amount,
		BalanceAfter:  account.Balance,
		Description:   desc,
		ReferenceID:   fmt.Sprintf("order-%d", orderID),
		Status:        string(wallet.TransactionStatusCompleted),
	}
	if _, err := db.Engine().Insert(ledger); err != nil {
		logger.Warn("insert electricity credit transaction failed", zap.Error(err))
	}

	return nil
}

func trySweepElectricity(recharge *ElectricityRecharge) {
	if recharge.EncryptedKey == "" || recharge.WalletAddress == "" {
		return
	}

	var sweepAmount float64
	if recharge.CryptoAmount != "" {
		fmt.Sscanf(recharge.CryptoAmount, "%f", &sweepAmount)
	}
	if sweepAmount <= 0 {
		return
	}

	txHash, err := hdwallet.SweepDeposit(
		recharge.EncryptedKey,
		recharge.WalletAddress,
		recharge.PaymentMethod,
		recharge.Network,
		sweepAmount,
	)
	if err != nil {
		logger.Warn("electricity sweep failed, will retry",
			zap.String("order_no", recharge.OrderNo),
			zap.Error(err))
		return
	}

	logger.Info("electricity sweep completed",
		zap.String("order_no", recharge.OrderNo),
		zap.String("sweep_tx", txHash))
}
