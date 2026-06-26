package strategy

import (
	"cloud-platform/backend/internal/shared/db"
)

// ===== Coin =====

func GetAllCoins(status string) ([]*Coin, error) {
	var coins []*Coin
	session := db.Engine().OrderBy("sort_order ASC, id ASC")
	if status != "" {
		session = session.Where("status = ?", status)
	}
	return coins, session.Find(&coins)
}

func GetCoinByCode(code string) (*Coin, error) {
	coin := &Coin{}
	has, err := db.Engine().Where("code = ?", code).Get(coin)
	if err != nil || !has {
		return nil, err
	}
	return coin, nil
}

func CreateCoin(coin *Coin) error {
	_, err := db.Engine().Insert(coin)
	return err
}

func UpdateCoin(coin *Coin) error {
	_, err := db.Engine().ID(coin.ID).AllCols().Update(coin)
	return err
}

// ===== Pool =====

func GetPools(coinCode string) ([]*Pool, error) {
	var pools []*Pool
	session := db.Engine().Where("status = 'active'").OrderBy("sort_order ASC, id ASC")
	if coinCode != "" {
		session = session.Where("coin_code = ?", coinCode)
	}
	return pools, session.Find(&pools)
}

func GetPoolByID(id int64) (*Pool, error) {
	pool := &Pool{}
	has, err := db.Engine().ID(id).Get(pool)
	if err != nil || !has {
		return nil, err
	}
	return pool, nil
}

func CreatePool(pool *Pool) error {
	_, err := db.Engine().Insert(pool)
	return err
}

func UpdatePool(pool *Pool) error {
	_, err := db.Engine().ID(pool.ID).AllCols().Update(pool)
	return err
}

func DeletePool(id int64) error {
	_, err := db.Engine().ID(id).Delete(&Pool{})
	return err
}

// ===== Strategy =====

func GetStrategiesByUserID(userID int64) ([]*Strategy, error) {
	var strategies []*Strategy
	return strategies, db.Engine().Where("user_id = ?", userID).OrderBy("created_at DESC").Find(&strategies)
}

func GetStrategyByID(id int64) (*Strategy, error) {
	s := &Strategy{}
	has, err := db.Engine().ID(id).Get(s)
	if err != nil || !has {
		return nil, err
	}
	return s, nil
}

func CreateStrategy(s *Strategy) error {
	_, err := db.Engine().Insert(s)
	return err
}

func UpdateStrategy(s *Strategy) error {
	_, err := db.Engine().ID(s.ID).AllCols().Update(s)
	return err
}

func DeleteStrategy(id int64) error {
	_, err := db.Engine().ID(id).Delete(&Strategy{})
	return err
}

// ===== Cross-module query helpers (raw table to avoid circular imports) =====

type contractRow struct {
	ID         int64  `xorm:"'id' pk"`
	UserID     int64  `xorm:"'user_id'"`
	ResourceNo string `xorm:"'resource_no'"`
	Status     string `xorm:"'status'"`
}

func (contractRow) TableName() string { return "miner_contracts" }

// GetActiveContractsByStrategyID returns all active contracts bound to this strategy.
func GetActiveContractsByStrategyID(strategyID int64) ([]*contractRow, error) {
	var rows []*contractRow
	err := db.Engine().
		Where("strategy_id = ? AND status = 'active' AND resource_no <> ''", strategyID).
		Find(&rows)
	return rows, err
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
