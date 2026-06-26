package contract

import (
	"strconv"
	"time"

	"cloud-platform/backend/internal/modules/miner"
	"cloud-platform/backend/internal/shared/db"
)

// ===== Contract repository =====

func GetContractByID(id int64) (*miner.MinerContract, error) {
	c := &miner.MinerContract{}
	has, err := db.Engine().ID(id).Get(c)
	if err != nil || !has {
		return nil, err
	}
	return c, nil
}

func GetContractsByUserID(userID int64, status string, page, pageSize int) ([]*miner.MinerContract, int64, error) {
	var contracts []*miner.MinerContract
	session := db.Engine().Where("1=1")
	if userID > 0 {
		session = session.Where("user_id = ?", userID)
	}
	if status != "" {
		session = session.Where("status = ?", status)
	}
	total, err := session.OrderBy("created_at DESC").Limit(pageSize, (page-1)*pageSize).FindAndCount(&contracts)
	return contracts, total, err
}

func UpdateContract(c *miner.MinerContract) error {
	_, err := db.Engine().ID(c.ID).AllCols().Update(c)
	return err
}

// ===== Cross-module helpers (avoid circular imports) =====

type orderRow struct {
	ID          int64      `xorm:"'id' pk"`
	UserID      int64      `xorm:"'user_id'"`
	Status      string     `xorm:"'status'"`
	CompletedAt *time.Time `xorm:"'completed_at'"`
}

func (orderRow) TableName() string { return "orders" }

func getOrderByID(id int64) (*orderRow, error) {
	o := &orderRow{}
	has, err := db.Engine().ID(id).Get(o)
	if err != nil || !has {
		return nil, err
	}
	return o, nil
}

type orderItemRow struct {
	ID          int64   `xorm:"'id' pk"`
	OrderID     int64   `xorm:"'order_id'"`
	ProductType string  `xorm:"'product_type'"`
	ProductID   int64   `xorm:"'product_id'"`
	MinerID     int64   `xorm:"'miner_id'"`
	ProductName string  `xorm:"'product_name'"`
	ProductSpec string  `xorm:"'product_spec'"`
	Quantity    int     `xorm:"'quantity'"`
	Region      string  `xorm:"'region'"`
	ElecPrice   string  `xorm:"'elec_price'"`
}

func (orderItemRow) TableName() string { return "order_items" }

func getOrderItemsByOrderID(orderID int64) ([]*orderItemRow, error) {
	var items []*orderItemRow
	return items, db.Engine().Where("order_id = ?", orderID).Find(&items)
}

type userRow struct {
	ID    int64  `xorm:"'id' pk"`
	Email string `xorm:"'email'"`
}

func (userRow) TableName() string { return "users" }

func getUserByID(id int64) (*userRow, error) {
	u := &userRow{}
	has, err := db.Engine().ID(id).Get(u)
	if err != nil || !has {
		return nil, err
	}
	return u, nil
}

func getHostedMinerByID(id int64) (*miner.HostedMiner, error) {
	h := &miner.HostedMiner{}
	has, err := db.Engine().ID(id).Get(h)
	if err != nil || !has {
		return nil, err
	}
	return h, nil
}

func getBaseMinerByID(id int64) (*miner.Miner, error) {
	m := &miner.Miner{}
	has, err := db.Engine().ID(id).Get(m)
	if err != nil || !has {
		return nil, err
	}
	return m, nil
}

func parseFloat(s string) (float64, error) {
	if s == "" {
		return 0, nil
	}
	return strconv.ParseFloat(s, 64)
}
