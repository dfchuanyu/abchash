package contract

import "time"

type MinerGroup struct {
	ID         int64     `json:"id" xorm:"'id' pk autoincr"`
	UserID     int64     `json:"user_id" xorm:"'user_id' notnull index"`
	Name       string    `json:"name" xorm:"varchar(100) notnull"`
	StrategyID *int64    `json:"strategy_id" xorm:"'strategy_id'"`
	CreatedAt  time.Time `json:"created_at" xorm:"created"`
	UpdatedAt  time.Time `json:"updated_at" xorm:"updated"`
}

func (MinerGroup) TableName() string { return "miner_groups" }

type MinerGroupRelation struct {
	ID           int64     `json:"id" xorm:"'id' pk autoincr"`
	MinerGroupID int64     `json:"miner_group_id" xorm:"'miner_group_id' notnull index"`
	ContractID   int64     `json:"contract_id" xorm:"'contract_id' notnull index"`
	CreatedAt    time.Time `json:"created_at" xorm:"created"`
}

func (MinerGroupRelation) TableName() string { return "miner_group_relations" }
