package banner

import "time"

type Banner struct {
	ID        int64     `json:"id" xorm:"'id' pk autoincr"`
	Title     string    `json:"title" xorm:"'title' varchar(200) notnull"`
	ImageURL  string    `json:"image_url" xorm:"'image_url' varchar(500) notnull"`
	LinkURL   string    `json:"link_url" xorm:"'link_url' varchar(500)"`
	Position  string    `json:"position" xorm:"'position' varchar(50) notnull default 'electricity'"`
	Remark    string    `json:"remark" xorm:"'remark' text"`
	SortOrder int       `json:"sort_order" xorm:"'sort_order' notnull default 0"`
	Enabled   bool      `json:"enabled" xorm:"'enabled' notnull default true"`
	CreatedAt time.Time `json:"created_at" xorm:"'created_at' created"`
	UpdatedAt time.Time `json:"updated_at" xorm:"'updated_at' updated"`
}

func (Banner) TableName() string {
	return "banners"
}

type CreateBannerRequest struct {
	Title     string `json:"title" binding:"required"`
	ImageURL  string `json:"image_url" binding:"required"`
	LinkURL   string `json:"link_url"`
	Position  string `json:"position"`
	Remark    string `json:"remark"`
	SortOrder int    `json:"sort_order"`
	Enabled   *bool  `json:"enabled"`
}

type UpdateBannerRequest struct {
	Title     *string `json:"title"`
	ImageURL  *string `json:"image_url"`
	LinkURL   *string `json:"link_url"`
	Position  *string `json:"position"`
	Remark    *string `json:"remark"`
	SortOrder *int    `json:"sort_order"`
	Enabled   *bool   `json:"enabled"`
}
