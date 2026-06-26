package wallet

import (
	"context"
	"fmt"
	"time"

	"cloud-platform/backend/internal/shared/db"
	"xorm.io/xorm"
)

type Repository struct{}

func NewRepository() *Repository {
	return &Repository{}
}

// ===== Transaction =====

func (r *Repository) CreateTransaction(ctx context.Context, tx *Transaction) error {
	_, err := db.Engine().Insert(tx)
	return err
}

type ListTransactionsQuery struct {
	Page     int    `form:"page,default=1"`
	PageSize int    `form:"page_size,default=20"`
	Type     string `form:"type"`
}

func (r *Repository) ListByUser(ctx context.Context, userID int64, query ListTransactionsQuery) ([]*Transaction, int64, error) {
	transactions := make([]*Transaction, 0)
	session := db.Engine().Where("user_id = ?", userID)

	if query.Type != "" {
		session = session.Where("type = ?", query.Type)
	}

	total, err := session.
		Desc("created_at").
		Limit(query.PageSize, (query.Page-1)*query.PageSize).
		FindAndCount(&transactions)
	if err != nil {
		return nil, 0, err
	}

	return transactions, total, nil
}

func (r *Repository) AdminListAll(ctx context.Context, txType string, page, pageSize int) ([]*Transaction, int64, error) {
	transactions := make([]*Transaction, 0)
	session := db.Engine().NewSession()
	defer session.Close()
	if txType != "" {
		session = session.Where("type = ?", txType)
	}
	total, err := session.
		Desc("created_at").
		Limit(pageSize, (page-1)*pageSize).
		FindAndCount(&transactions)
	if err != nil {
		return nil, 0, err
	}
	return transactions, total, nil
}

func (r *Repository) AdjustBalance(ctx context.Context, userID int64, amount float64, tx *Transaction) error {
	return db.Transaction(func(session *xorm.Session) error {
		if _, err := session.Insert(tx); err != nil {
			return err
		}
		if _, err := session.Exec("UPDATE users SET balance = balance + ? WHERE id = ?", amount, userID); err != nil {
			return err
		}
		return nil
	})
}

// ===== RechargeOrder =====

func (r *Repository) CreateRechargeOrder(ctx context.Context, order *RechargeOrder) error {
	_, err := db.Engine().Insert(order)
	return err
}

func (r *Repository) FindRechargeOrderByNo(ctx context.Context, orderNo string) (*RechargeOrder, error) {
	order := &RechargeOrder{}
	has, err := db.Engine().Where("order_no = ?", orderNo).Get(order)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil
	}
	return order, nil
}

func (r *Repository) FindRechargeOrderByID(ctx context.Context, id int64) (*RechargeOrder, error) {
	order := &RechargeOrder{}
	has, err := db.Engine().ID(id).Get(order)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil
	}
	return order, nil
}

func (r *Repository) UpdateRechargeOrder(ctx context.Context, order *RechargeOrder) error {
	_, err := db.Engine().ID(order.ID).AllCols().Update(order)
	return err
}

func (r *Repository) ListRechargeOrdersByUser(ctx context.Context, userID int64, page, pageSize int) ([]*RechargeOrder, int64, error) {
	orders := make([]*RechargeOrder, 0)
	total, err := db.Engine().
		Where("user_id = ?", userID).
		Desc("created_at").
		Limit(pageSize, (page-1)*pageSize).
		FindAndCount(&orders)
	if err != nil {
		return nil, 0, err
	}
	return orders, total, nil
}

func (r *Repository) AdminListRechargeOrders(ctx context.Context, status string, page, pageSize int) ([]*RechargeOrder, int64, error) {
	orders := make([]*RechargeOrder, 0)
	session := db.Engine().NewSession()
	defer session.Close()

	if status != "" {
		session = session.Where("status = ?", status)
	}

	total, err := session.
		Desc("created_at").
		Limit(pageSize, (page-1)*pageSize).
		FindAndCount(&orders)
	if err != nil {
		return nil, 0, err
	}
	return orders, total, nil
}

// FindPendingOrders finds orders awaiting on-chain deposit (no txhash yet)
func (r *Repository) FindPendingOrders(ctx context.Context) ([]*RechargeOrder, error) {
	orders := make([]*RechargeOrder, 0)
	err := db.Engine().
		Where("status = ?", string(RechargeStatusPending)).
		Where("expired_at > ?", time.Now()).
		Find(&orders)
	return orders, err
}

// FindSubmittedOrders finds orders with txhash awaiting confirmation
func (r *Repository) FindSubmittedOrders(ctx context.Context) ([]*RechargeOrder, error) {
	orders := make([]*RechargeOrder, 0)
	err := db.Engine().
		Where("status IN (?, ?)", string(RechargeStatusSubmitted), string(RechargeStatusConfirming)).
		Where("expired_at > ?", time.Now()).
		Find(&orders)
	return orders, err
}

func (r *Repository) ExpirePendingOrders(ctx context.Context) error {
	_, err := db.Engine().
		Where("status = ?", string(RechargeStatusPending)).
		Where("expired_at < ?", time.Now()).
		Cols("status", "updated_at").
		Update(&RechargeOrder{
			Status:    string(RechargeStatusExpired),
			UpdatedAt: time.Now(),
		})
	return err
}

// ===== DepositAddress =====

func (r *Repository) CreateDepositAddress(ctx context.Context, addr *DepositAddress) error {
	_, err := db.Engine().Insert(addr)
	return err
}

func (r *Repository) FindDepositAddressByOrderID(ctx context.Context, orderID int64) (*DepositAddress, error) {
	addr := &DepositAddress{}
	has, err := db.Engine().Where("recharge_order_id = ?", orderID).Get(addr)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil
	}
	return addr, nil
}

func (r *Repository) UpdateDepositAddress(ctx context.Context, addr *DepositAddress) error {
	_, err := db.Engine().ID(addr.ID).AllCols().Update(addr)
	return err
}

// FindUnsweptAddresses finds confirmed deposit addresses whose funds haven't been swept
func (r *Repository) FindUnsweptAddresses(ctx context.Context) ([]*DepositAddress, error) {
	addrs := make([]*DepositAddress, 0)
	err := db.Engine().
		Where("swept = ?", false).
		Where("detected_amount > 0").
		Where("detected_tx_hash != ''").
		Find(&addrs)
	return addrs, err
}

// ===== Admin HD Wallet Queries =====

type AdminDepositQuery struct {
	Source   string `form:"source"`
	Currency string `form:"currency"`
	Network  string `form:"network"`
	Swept    string `form:"swept"`
	Address  string `form:"address"`
	Page     int    `form:"page"`
	PageSize int    `form:"page_size"`
}

func (r *Repository) AdminListDepositAddresses(ctx context.Context, q AdminDepositQuery) ([]*DepositAddress, int64, error) {
	session := db.Engine().NewSession()
	defer session.Close()

	if q.Source != "" {
		session.Where("source = ?", q.Source)
	}
	if q.Currency != "" {
		session.Where("currency = ?", q.Currency)
	}
	if q.Network != "" {
		session.Where("network = ?", q.Network)
	}
	if q.Swept == "true" {
		session.Where("swept = ?", true)
	} else if q.Swept == "false" {
		session.Where("swept = ?", false)
	}
	if q.Address != "" {
		session.Where("address LIKE ?", "%"+q.Address+"%")
	}

	total, err := session.Count(&DepositAddress{})
	if err != nil {
		return nil, 0, err
	}

	session2 := db.Engine().NewSession()
	defer session2.Close()
	if q.Source != "" {
		session2.Where("source = ?", q.Source)
	}
	if q.Currency != "" {
		session2.Where("currency = ?", q.Currency)
	}
	if q.Network != "" {
		session2.Where("network = ?", q.Network)
	}
	if q.Swept == "true" {
		session2.Where("swept = ?", true)
	} else if q.Swept == "false" {
		session2.Where("swept = ?", false)
	}
	if q.Address != "" {
		session2.Where("address LIKE ?", "%"+q.Address+"%")
	}

	addrs := make([]*DepositAddress, 0)
	offset := (q.Page - 1) * q.PageSize
	err = session2.Desc("id").Limit(q.PageSize, offset).Find(&addrs)
	return addrs, total, err
}

func (r *Repository) FindDepositAddressByID(ctx context.Context, id int64) (*DepositAddress, error) {
	addr := &DepositAddress{}
	has, err := db.Engine().ID(id).Get(addr)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil
	}
	return addr, nil
}

func (r *Repository) CountDepositAddresses(ctx context.Context) (total int64, swept int64, err error) {
	total, err = db.Engine().Count(&DepositAddress{})
	if err != nil {
		return
	}
	swept, err = db.Engine().Where("swept = ?", true).Count(&DepositAddress{})
	return
}

func (r *Repository) SumDetectedAmount(ctx context.Context) (float64, error) {
	type result struct {
		Total float64 `json:"total"`
	}
	var r1 result
	_, err := db.Engine().SQL("SELECT COALESCE(SUM(detected_amount), 0) as total FROM deposit_addresses WHERE detected_amount > 0").Get(&r1)
	return r1.Total, err
}

func (r *Repository) SumSweptAmount(ctx context.Context) (float64, error) {
	type result struct {
		Total float64 `json:"total"`
	}
	var r1 result
	_, err := db.Engine().SQL("SELECT COALESCE(SUM(detected_amount), 0) as total FROM deposit_addresses WHERE swept = true").Get(&r1)
	return r1.Total, err
}

// ===== Balance Operations (transactional) =====

func (r *Repository) ProcessRecharge(ctx context.Context, order *RechargeOrder, tx *Transaction, amount float64) error {
	return db.Transaction(func(session *xorm.Session) error {
		if _, err := session.ID(order.ID).AllCols().Update(order); err != nil {
			return err
		}
		if _, err := session.Insert(tx); err != nil {
			return err
		}
		if _, err := session.Exec("UPDATE users SET balance = balance + ? WHERE id = ?", amount, order.UserID); err != nil {
			return err
		}
		return nil
	})
}

// ===== Order Payments (non-recharge) =====

type orderPayment struct {
	ID              int64      `xorm:"'id' pk autoincr"`
	OrderID         int64      `xorm:"'order_id'"`
	PaymentNo       string     `xorm:"'payment_no'"`
	PaymentMethod   string     `xorm:"'payment_method'"`
	PaymentNetwork  string     `xorm:"'payment_network'"`
	WalletAddress   string     `xorm:"'wallet_address'"`
	TxHash          string     `xorm:"'tx_hash'"`
	Confirmations   int        `xorm:"'confirmations'"`
	RequiredConfirm int        `xorm:"'required_confirm'"`
	Status          string     `xorm:"'status'"`
	PaidAt          *time.Time `xorm:"'paid_at'"`
	CreatedAt       time.Time  `xorm:"'created_at'"`
}

func (orderPayment) TableName() string { return "order_payments" }

func (r *Repository) FindPendingOrderPayments(ctx context.Context) ([]*orderPayment, error) {
	var ops []*orderPayment
	err := db.Engine().
		Where("status = 'pending'").
		Where("expired_at > ?", time.Now()).
		Where("wallet_address != ''").
		Find(&ops)
	return ops, err
}

func (r *Repository) FindSubmittedOrderPayments(ctx context.Context) ([]*orderPayment, error) {
	var ops []*orderPayment
	err := db.Engine().
		Where("status = 'submitted'").
		Where("tx_hash != ''").
		Find(&ops)
	return ops, err
}

func (r *Repository) UpdateOrderPayment(ctx context.Context, op *orderPayment) error {
	_, err := db.Engine().ID(op.ID).
		Cols("tx_hash", "confirmations", "required_confirm", "status", "paid_at").
		Update(op)
	return err
}

func (r *Repository) ConfirmOrderPayment(ctx context.Context, orderID int64, payStatus string) error {
	if payStatus == "confirmed" {
		now := time.Now()
		_, err := db.Engine().Exec(
			"UPDATE orders SET status='paid', payment_status='confirmed', paid_amount=payable_amount, paid_at=?, updated_at=NOW() WHERE id=?",
			now, orderID)
		return err
	}
	_, err := db.Engine().Exec(
		"UPDATE orders SET payment_status='submitted', updated_at=NOW() WHERE id=? AND payment_status='pending'",
		orderID)
	return err
}

func (r *Repository) Deduct(ctx context.Context, userID int64, amount float64, tx *Transaction) error {
	return db.Transaction(func(session *xorm.Session) error {
		if _, err := session.Insert(tx); err != nil {
			return err
		}
		result, err := session.Exec(
			"UPDATE users SET balance = balance - ? WHERE id = ? AND balance >= ?",
			amount, userID, amount)
		if err != nil {
			return err
		}
		affected, _ := result.RowsAffected()
		if affected == 0 {
			return fmt.Errorf("余额不足")
		}
		return nil
	})
}
