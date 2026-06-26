package instalment

import (
	"fmt"
	"math"
	"time"

	"cloud-platform/backend/internal/shared/db"
	"cloud-platform/backend/internal/shared/logger"
	"go.uber.org/zap"
)

// Repository

func CreateInstalment(i *Instalment) error {
	_, err := db.Engine().Insert(i)
	return err
}

func GetInstalments() ([]*Instalment, error) {
	var list []*Instalment
	return list, db.Engine().Where("status = 'active'").Find(&list)
}

func GetInstalmentByID(id int64) (*Instalment, error) {
	i := &Instalment{}
	has, err := db.Engine().ID(id).Get(i)
	if err != nil || !has {
		return nil, err
	}
	return i, nil
}

func UpdateInstalment(i *Instalment) error {
	_, err := db.Engine().ID(i.ID).AllCols().Update(i)
	return err
}

func CreateInstalmentOrder(o *InstalmentOrder) error {
	_, err := db.Engine().Insert(o)
	return err
}

func GetInstalmentOrderByID(id int64) (*InstalmentOrder, error) {
	o := &InstalmentOrder{}
	has, err := db.Engine().ID(id).Get(o)
	if err != nil || !has {
		return nil, err
	}
	return o, nil
}

func GetInstalmentOrdersByUserID(userID int64) ([]*InstalmentOrder, error) {
	var list []*InstalmentOrder
	return list, db.Engine().Where("user_id = ?", userID).OrderBy("created_at DESC").Find(&list)
}

func GetDueInstalmentOrders() ([]*InstalmentOrder, error) {
	var list []*InstalmentOrder
	return list, db.Engine().
		Where("status IN ('active', 'new') AND next_pay_date <= ?", time.Now()).
		Find(&list)
}

func UpdateInstalmentOrder(o *InstalmentOrder) error {
	_, err := db.Engine().ID(o.ID).AllCols().Update(o)
	return err
}

// Service

type walletRow struct {
	ID      int64   `xorm:"'id' pk"`
	UserID  int64   `xorm:"'user_id'"`
	Balance float64 `xorm:"'balance'"`
}

func (walletRow) TableName() string { return "wallets" }

func InstalmentPaymentJob() error {
	orders, err := GetDueInstalmentOrders()
	if err != nil {
		logger.Error("get due instalment orders failed", zap.Error(err))
		return err
	}

	for _, o := range orders {
		if err := processInstalmentPayment(o); err != nil {
			logger.Error("instalment payment failed",
				zap.Int64("order_id", o.ID),
				zap.Error(err),
			)
		}
	}
	return nil
}

func processInstalmentPayment(o *InstalmentOrder) error {
	w := &walletRow{}
	has, err := db.Engine().Where("user_id = ?", o.UserID).Get(w)
	if err != nil || !has {
		return fmt.Errorf("wallet not found for user %d", o.UserID)
	}

	if w.Balance < o.MonthlyAmount {
		o.Status = "overdue"
		return UpdateInstalmentOrder(o)
	}

	w.Balance -= o.MonthlyAmount
	if _, err := db.Engine().ID(w.ID).Cols("balance").Update(w); err != nil {
		return err
	}

	o.PaidAmount += o.MonthlyAmount
	o.RemainderPeriod--

	if o.RemainderPeriod <= 0 {
		o.Status = "finished"
		o.NextPayDate = nil
	} else {
		o.Status = "active"
		next := time.Now().AddDate(0, 1, 0)
		o.NextPayDate = &next
	}

	return UpdateInstalmentOrder(o)
}

func PayAllRemaining(userID, instalmentOrderID int64) error {
	o, err := GetInstalmentOrderByID(instalmentOrderID)
	if err != nil || o == nil || o.UserID != userID {
		return fmt.Errorf("instalment order not found")
	}
	if o.Status == "finished" {
		return fmt.Errorf("already finished")
	}

	remaining := o.TotalAmount - o.PaidAmount

	w := &walletRow{}
	has, err := db.Engine().Where("user_id = ?", userID).Get(w)
	if err != nil || !has {
		return fmt.Errorf("wallet not found")
	}
	if w.Balance < remaining {
		return fmt.Errorf("insufficient balance: need %.2f, have %.2f", remaining, w.Balance)
	}

	w.Balance -= remaining
	if _, err := db.Engine().ID(w.ID).Cols("balance").Update(w); err != nil {
		return err
	}

	o.PaidAmount = o.TotalAmount
	o.RemainderPeriod = 0
	o.Status = "finished"
	o.NextPayDate = nil
	return UpdateInstalmentOrder(o)
}

func CalcInstalmentPlan(totalAmount float64, inst *Instalment) (downPayment, monthly float64, periods int) {
	downPayment = totalAmount * inst.DownPayment
	remaining := totalAmount - downPayment
	totalWithFee := remaining * (1 + inst.FeeRate)
	periods = inst.Period
	monthly = math.Ceil(totalWithFee/float64(periods)*100) / 100
	return
}
