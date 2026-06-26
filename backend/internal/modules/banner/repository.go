package banner

import (
	"cloud-platform/backend/internal/shared/db"
)

type Repository struct{}

func (r *Repository) Create(b *Banner) error {
	_, err := db.Engine().Insert(b)
	return err
}

func (r *Repository) GetByID(id int64) (*Banner, error) {
	b := &Banner{}
	has, err := db.Engine().ID(id).Get(b)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil
	}
	return b, nil
}

func (r *Repository) Update(b *Banner) error {
	_, err := db.Engine().ID(b.ID).AllCols().Update(b)
	return err
}

func (r *Repository) Delete(id int64) error {
	_, err := db.Engine().ID(id).Delete(&Banner{})
	return err
}

func (r *Repository) ListAll() ([]Banner, error) {
	var banners []Banner
	err := db.Engine().OrderBy("sort_order ASC, id DESC").Find(&banners)
	return banners, err
}

func (r *Repository) ListEnabled(position string) ([]Banner, error) {
	var banners []Banner
	sess := db.Engine().Where("enabled = ?", true)
	if position != "" {
		sess = sess.And("position = ?", position)
	}
	err := sess.OrderBy("sort_order ASC, id DESC").Find(&banners)
	return banners, err
}
