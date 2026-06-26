package rental

import (
	"fmt"

	"cloud-platform/backend/internal/shared/db"
	"xorm.io/xorm"
)

// ===== MinerRental =====

func GetRentalByID(id int64) (*MinerRental, error) {
	r := &MinerRental{}
	has, err := db.Engine().ID(id).Get(r)
	if err != nil || !has {
		return nil, err
	}
	return r, nil
}

func GetRentalBySlug(slug string) (*MinerRental, error) {
	r := &MinerRental{}
	has, err := db.Engine().Where("slug = ?", slug).Get(r)
	if err != nil || !has {
		return nil, err
	}
	return r, nil
}

func ListActiveRentals(rentalType string) ([]*MinerRental, error) {
	s := db.Engine().Where("status = ?", "active")
	if rentalType != "" {
		s = s.Where("rental_type = ?", rentalType)
	}
	var list []*MinerRental
	err := s.OrderBy("created_at DESC").Find(&list)
	return list, err
}

func AdminListRentals(rentalType string, page, pageSize int) ([]*MinerRental, int64, error) {
	s := db.Engine().NewSession()
	defer s.Close()
	if rentalType != "" {
		s = s.Where("rental_type = ?", rentalType)
	}
	list := make([]*MinerRental, 0)
	total, err := s.Desc("created_at").Limit(pageSize, (page-1)*pageSize).FindAndCount(&list)
	return list, total, err
}

func CreateRental(r *MinerRental) error {
	_, err := db.Engine().Insert(r)
	return err
}

func UpdateRental(r *MinerRental) error {
	_, err := db.Engine().ID(r.ID).AllCols().Update(r)
	return err
}

func DeleteRental(id int64) error {
	_, err := db.Engine().ID(id).Delete(&MinerRental{})
	return err
}

func DeductRentalStock(session *xorm.Session, rentalID int64, qty int) error {
	result, err := session.Exec(
		"UPDATE miner_rentals SET available_qty = available_qty - ?, updated_at = NOW() WHERE id = ? AND available_qty >= ?",
		qty, rentalID, qty,
	)
	if err != nil {
		return err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("库存不足: rentalID=%d, qty=%d", rentalID, qty)
	}
	return nil
}

func RestoreRentalStock(session *xorm.Session, rentalID int64, qty int) error {
	_, err := session.Exec(
		"UPDATE miner_rentals SET available_qty = available_qty + ?, updated_at = NOW() WHERE id = ?",
		qty, rentalID,
	)
	return err
}

// ===== RentalContract =====

func CreateContract(c *RentalContract) error {
	_, err := db.Engine().Insert(c)
	return err
}

func GetActiveRentalContracts() ([]*RentalContract, error) {
	var list []*RentalContract
	err := db.Engine().Where("status = ?", "active").Find(&list)
	return list, err
}

func GetContractByID(id int64) (*RentalContract, error) {
	c := &RentalContract{}
	has, err := db.Engine().ID(id).Get(c)
	if err != nil || !has {
		return nil, err
	}
	return c, nil
}

func UpdateContract(c *RentalContract) error {
	_, err := db.Engine().ID(c.ID).AllCols().Update(c)
	return err
}
