package miner

import (
	"fmt"
	"math/rand"
	"time"

	"cloud-platform/backend/internal/shared/db"
)

type SalesBatch struct {
	ID            int64     `json:"id" xorm:"'id' pk autoincr"`
	MinerID       int64     `json:"miner_id" xorm:"'miner_id' notnull index"`
	BatchNo       string    `json:"batch_no" xorm:"varchar(50) notnull unique"`
	Stock         int       `json:"stock" xorm:"notnull default 0"`
	InitialStock  int       `json:"initial_stock" xorm:"notnull default 0"`
	Status        string    `json:"status" xorm:"varchar(20) notnull default 'closed'"` // closed, selling, sold_out, for_sale
	PayCurrencies string    `json:"pay_currencies" xorm:"text"`                         // JSON: ["usdt-trc20","btc"]
	LimitCount    int       `json:"limit_count" xorm:"default 0"`
	Category      string    `json:"category" xorm:"varchar(20) default 'normal'"`       // normal, hosting, upgrade
	Price         float64   `json:"price" xorm:"decimal(14,2) default 0"`
	HostingFee    float64   `json:"hosting_fee" xorm:"decimal(14,2) default 0"`
	CreatedAt     time.Time `json:"created_at" xorm:"created"`
	UpdatedAt     time.Time `json:"updated_at" xorm:"updated"`
}

func (SalesBatch) TableName() string { return "sales_batches" }

func generateBatchNo() string {
	return fmt.Sprintf("SB%s%04d", time.Now().Format("060102"), rand.Intn(10000))
}

// Repository

func CreateSalesBatch(b *SalesBatch) error {
	if b.BatchNo == "" {
		b.BatchNo = generateBatchNo()
	}
	_, err := db.Engine().Insert(b)
	return err
}

func GetSalesBatchByID(id int64) (*SalesBatch, error) {
	b := &SalesBatch{}
	has, err := db.Engine().ID(id).Get(b)
	if err != nil || !has {
		return nil, err
	}
	return b, nil
}

func GetSalesBatches(minerID int64, status string, page, pageSize int) ([]*SalesBatch, int64, error) {
	var batches []*SalesBatch
	session := db.Engine().NewSession()
	defer session.Close()
	if minerID > 0 {
		session = session.Where("miner_id = ?", minerID)
	}
	if status != "" {
		session = session.Where("status = ?", status)
	}
	total, err := session.OrderBy("created_at DESC").Limit(pageSize, (page-1)*pageSize).FindAndCount(&batches)
	return batches, total, err
}

func UpdateSalesBatch(b *SalesBatch) error {
	_, err := db.Engine().ID(b.ID).AllCols().Update(b)
	return err
}

func GetSellingBatchByMinerID(minerID int64) (*SalesBatch, error) {
	b := &SalesBatch{}
	has, err := db.Engine().Where("miner_id = ? AND status IN ('selling','for_sale')", minerID).Get(b)
	if err != nil || !has {
		return nil, err
	}
	return b, nil
}

// Service

func DeductBatchStock(batchID int64, qty int) error {
	b, err := GetSalesBatchByID(batchID)
	if err != nil || b == nil {
		return fmt.Errorf("batch not found")
	}
	if b.Stock < qty {
		return fmt.Errorf("insufficient stock")
	}
	b.Stock -= qty
	if b.Stock == 0 {
		b.Status = "sold_out"
	}
	return UpdateSalesBatch(b)
}

func RestoreBatchStock(batchID int64, qty int) error {
	b, err := GetSalesBatchByID(batchID)
	if err != nil || b == nil {
		return fmt.Errorf("batch not found")
	}
	b.Stock += qty
	if b.Status == "sold_out" {
		b.Status = "selling"
	}
	return UpdateSalesBatch(b)
}
