package billing

import (
	"cloud-platform/backend/internal/modules/wallet"
	"cloud-platform/backend/internal/shared/db"
)

// GetOrCreateElectricityAccount 获取或创建用户电费账户
func GetOrCreateElectricityAccount(userID int64) (*ElectricityAccount, error) {
	account := &ElectricityAccount{}
	has, err := db.Engine().Where("user_id = ?", userID).Get(account)
	if err != nil {
		return nil, err
	}
	if has {
		return account, nil
	}

	account = &ElectricityAccount{
		UserID: userID,
	}
	_, err = db.Engine().Insert(account)
	if err != nil {
		return nil, err
	}
	return account, nil
}

// UpdateElectricityAccount 更新电费账户
func UpdateElectricityAccount(account *ElectricityAccount) error {
	_, err := db.Engine().ID(account.ID).AllCols().Update(account)
	return err
}

// CreateElectricityRecharge 创建充值记录
func CreateElectricityRecharge(recharge *ElectricityRecharge) error {
	_, err := db.Engine().Insert(recharge)
	return err
}

// GetElectricityRechargeByID 按 ID 查询充值记录
func GetElectricityRechargeByID(id int64) (*ElectricityRecharge, error) {
	r := &ElectricityRecharge{}
	has, err := db.Engine().ID(id).Get(r)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil
	}
	return r, nil
}

// GetElectricityRechargeByOrderNo 按充值单号查询
func GetElectricityRechargeByOrderNo(orderNo string) (*ElectricityRecharge, error) {
	r := &ElectricityRecharge{}
	has, err := db.Engine().Where("order_no = ?", orderNo).Get(r)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil
	}
	return r, nil
}

func ListPendingElectricityRecharges() ([]*ElectricityRecharge, error) {
	list := make([]*ElectricityRecharge, 0)
	err := db.Engine().Where("status = ?", string(ElectricityRechargeStatusPending)).
		Desc("created_at").
		Find(&list)
	return list, err
}

// ListElectricityRecharges 用户充值记录列表
func ListElectricityRecharges(userID int64, page, pageSize int) ([]*ElectricityRecharge, int64, error) {
	var list []*ElectricityRecharge
	session := db.Engine().Where("user_id = ?", userID)
	total, err := session.Desc("created_at").
		Limit(pageSize, (page-1)*pageSize).
		FindAndCount(&list)
	if err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// AdminListElectricityRecharges 管理端充值记录列表
func AdminListElectricityRecharges(status string, page, pageSize int) ([]*ElectricityRecharge, int64, error) {
	var list []*ElectricityRecharge
	session := db.Engine().NewSession()
	defer session.Close()

	if status != "" {
		session = session.Where("status = ?", status)
	}

	total, err := session.Desc("created_at").
		Limit(pageSize, (page-1)*pageSize).
		FindAndCount(&list)
	if err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// GetDepositAddressByElectricityID returns the deposit address linked to an electricity recharge
func GetDepositAddressByElectricityID(rechargeID int64) *wallet.DepositAddress {
	addr := &wallet.DepositAddress{}
	has, err := db.Engine().
		Where("source = ?", wallet.DepositSourceElectricity).
		Where("recharge_order_id = ?", rechargeID).
		Get(addr)
	if err != nil || !has {
		return nil
	}
	return addr
}

// UpdateElectricityRecharge 更新充值记录
func UpdateElectricityRecharge(recharge *ElectricityRecharge) error {
	_, err := db.Engine().ID(recharge.ID).AllCols().Update(recharge)
	return err
}
