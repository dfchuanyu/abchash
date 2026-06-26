package farm

import "time"

// ===== 矿机分组 =====

type MinerGroup struct {
	ID          int64     `json:"id" xorm:"'id' pk autoincr"`
	FarmID      int64     `json:"farm_id" xorm:"'farm_id' notnull index"`
	Name        string    `json:"name" xorm:"varchar(100) notnull"`
	Description string    `json:"description" xorm:"varchar(500)"`
	Color       string    `json:"color" xorm:"varchar(20) default '#1890ff'"`
	CreatedAt   time.Time `json:"created_at" xorm:"created"`
	UpdatedAt   time.Time `json:"updated_at" xorm:"updated"`
}

func (MinerGroup) TableName() string { return "farm_miner_groups" }

// ===== 矿机标签 =====

type MinerTag struct {
	ID        int64     `json:"id" xorm:"'id' pk autoincr"`
	Name      string    `json:"name" xorm:"varchar(50) notnull unique"`
	Color     string    `json:"color" xorm:"varchar(20) default '#1890ff'"`
	CreatedAt time.Time `json:"created_at" xorm:"created"`
}

func (MinerTag) TableName() string { return "farm_miner_tags" }

// MinerTagRelation links tags to miners (many-to-many).
type MinerTagRelation struct {
	ID              int64 `json:"id" xorm:"'id' pk autoincr"`
	MinerResourceID int64 `json:"miner_resource_id" xorm:"'miner_resource_id' notnull index"`
	TagID           int64 `json:"tag_id" xorm:"'tag_id' notnull index"`
}

func (MinerTagRelation) TableName() string { return "farm_miner_tag_relations" }

// ===== 机架位置 =====

type RackLocation struct {
	ID          int64     `json:"id" xorm:"'id' pk autoincr"`
	FarmID      int64     `json:"farm_id" xorm:"'farm_id' notnull index"`
	Building    string    `json:"building" xorm:"varchar(100)"`
	Room        string    `json:"room" xorm:"varchar(100)"`
	Row         string    `json:"row" xorm:"varchar(50)"`
	RackNo      string    `json:"rack_no" xorm:"varchar(50) notnull"`
	SlotCount   int       `json:"slot_count" xorm:"default 42"`
	Description string    `json:"description" xorm:"varchar(500)"`
	CreatedAt   time.Time `json:"created_at" xorm:"created"`
	UpdatedAt   time.Time `json:"updated_at" xorm:"updated"`
}

func (RackLocation) TableName() string { return "farm_rack_locations" }

// MinerRackSlot records which rack slot a miner occupies.
type MinerRackSlot struct {
	ID              int64 `json:"id" xorm:"'id' pk autoincr"`
	MinerResourceID int64 `json:"miner_resource_id" xorm:"'miner_resource_id' notnull unique index"`
	RackLocationID  int64 `json:"rack_location_id" xorm:"'rack_location_id' notnull index"`
	SlotNumber      int   `json:"slot_number" xorm:"notnull"`
}

func (MinerRackSlot) TableName() string { return "farm_miner_rack_slots" }
