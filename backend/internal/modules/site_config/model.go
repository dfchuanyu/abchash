package site_config

import (
	"time"

	"cloud-platform/backend/internal/shared/db"
)

const (
	ConfigKeyAnalysisMinerID = "homepage_analysis_miner_id"
)

type SiteConfig struct {
	ID        int64     `json:"id" xorm:"pk autoincr"`
	ConfigKey string    `json:"config_key" xorm:"varchar(100) notnull unique"`
	ConfigVal string    `json:"config_value" xorm:"text notnull"`
	Remark    string    `json:"remark" xorm:"varchar(255)"`
	UpdatedAt time.Time `json:"updated_at" xorm:"updated"`
}

func (SiteConfig) TableName() string { return "site_config" }

func GetConfig(key string) (string, error) {
	var c SiteConfig
	found, err := db.Engine().Where("config_key = ?", key).Get(&c)
	if err != nil {
		return "", err
	}
	if !found {
		return "", nil
	}
	return c.ConfigVal, nil
}

func SetConfig(key, value, remark string) error {
	var c SiteConfig
	found, err := db.Engine().Where("config_key = ?", key).Get(&c)
	if err != nil {
		return err
	}
	if found {
		c.ConfigVal = value
		if remark != "" {
			c.Remark = remark
		}
		_, err = db.Engine().ID(c.ID).Cols("config_val", "remark", "updated_at").Update(&c)
		return err
	}
	c = SiteConfig{
		ConfigKey: key,
		ConfigVal: value,
		Remark:    remark,
	}
	_, err = db.Engine().Insert(&c)
	return err
}

func ListConfigs() ([]SiteConfig, error) {
	var configs []SiteConfig
	err := db.Engine().Find(&configs)
	return configs, err
}
