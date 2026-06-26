package farm

import (
	"fmt"
	"time"

	"cloud-platform/backend/internal/shared/db"
)

// ===== IP 修正规则 =====

type CorrectIpRule struct {
	ID        int64     `json:"id" xorm:"'id' pk autoincr"`
	IP        string    `json:"ip" xorm:"'ip' varchar(50) notnull unique"`
	FreqCode  string    `json:"freq_code" xorm:"varchar(50)"`
	PanelCode string    `json:"panel_code" xorm:"varchar(50)"`
	CreatedAt time.Time `json:"created_at" xorm:"created"`
}

func (CorrectIpRule) TableName() string { return "farm_correct_ip_rules" }

// ===== 矿机频率配置 =====
// 不同矿场 + 不同矿机型号可配置不同的频率/电压/ema，
// SetMinerStrategy 下发策略时自动匹配并覆盖默认值。
// 匹配优先级: (farm_code + algo + code) > (algo + code) > 策略默认值

type MinerFreq struct {
	ID          int64     `json:"id" xorm:"'id' pk autoincr"`
	FarmCode    string    `json:"farm_code" xorm:"varchar(50) index"`
	Algo        string    `json:"algo" xorm:"varchar(50) notnull"`
	Code        string    `json:"code" xorm:"varchar(100)"`
	Freq        string    `json:"freq" xorm:"varchar(50)"`
	Voltage     string    `json:"voltage" xorm:"varchar(50)"`
	SramVoltage string    `json:"sram_voltage" xorm:"varchar(50)"`
	MemParam    string    `json:"mem_param" xorm:"varchar(100)"`
	CreatedAt   time.Time `json:"created_at" xorm:"created"`
	UpdatedAt   time.Time `json:"updated_at" xorm:"updated"`
}

func (MinerFreq) TableName() string { return "farm_miner_freqs" }

// ===== Repository =====

func CreateCorrectIpRule(r *CorrectIpRule) error {
	_, err := db.Engine().Insert(r)
	return err
}

func GetCorrectIpRules() ([]*CorrectIpRule, error) {
	var list []*CorrectIpRule
	return list, db.Engine().OrderBy("id DESC").Find(&list)
}

func GetCorrectIpRuleByIP(ip string) (*CorrectIpRule, error) {
	r := &CorrectIpRule{}
	has, err := db.Engine().Where("ip = ?", ip).Get(r)
	if err != nil || !has {
		return nil, err
	}
	return r, nil
}

func DeleteCorrectIpRule(id int64) error {
	_, err := db.Engine().ID(id).Delete(&CorrectIpRule{})
	return err
}

func CreateMinerFreq(f *MinerFreq) error {
	_, err := db.Engine().Insert(f)
	return err
}

func GetMinerFreqs() ([]*MinerFreq, error) {
	var list []*MinerFreq
	return list, db.Engine().OrderBy("id DESC").Find(&list)
}

// LookupMinerFreq finds the best-matching frequency profile for a miner.
// Priority: exact (farm_code + algo + code) > global (algo + code, farm_code='') > nil
func LookupMinerFreq(farmCode, algo, code string) *MinerFreq {
	if algo == "" || code == "" {
		return nil
	}
	// Try farm-specific match first
	if farmCode != "" {
		f := &MinerFreq{}
		has, err := db.Engine().
			Where("farm_code = ? AND algo = ? AND code = ?", farmCode, algo, code).
			Get(f)
		if err == nil && has {
			return f
		}
	}
	// Fall back to global (farm_code empty)
	f := &MinerFreq{}
	has, err := db.Engine().
		Where("(farm_code = '' OR farm_code IS NULL) AND algo = ? AND code = ?", algo, code).
		Get(f)
	if err == nil && has {
		return f
	}
	return nil
}

func UpdateMinerFreq(f *MinerFreq) error {
	_, err := db.Engine().ID(f.ID).AllCols().Update(f)
	return err
}

func DeleteMinerFreq(id int64) error {
	_, err := db.Engine().ID(id).Delete(&MinerFreq{})
	return err
}

// ===== 矿机交换 =====

func ExchangeIP(minerResourceID1, minerResourceID2 int64) error {
	m1, err := GetMinerResourceByID(minerResourceID1)
	if err != nil || m1 == nil {
		return fmt.Errorf("miner 1 not found")
	}
	m2, err := GetMinerResourceByID(minerResourceID2)
	if err != nil || m2 == nil {
		return fmt.Errorf("miner 2 not found")
	}

	m1.IP, m2.IP = m2.IP, m1.IP
	if err := UpdateMinerResource(m1); err != nil {
		return err
	}
	return UpdateMinerResource(m2)
}

func ExchangeMiner(minerResourceID1, minerResourceID2 int64) error {
	m1, err := GetMinerResourceByID(minerResourceID1)
	if err != nil || m1 == nil {
		return fmt.Errorf("miner 1 not found")
	}
	m2, err := GetMinerResourceByID(minerResourceID2)
	if err != nil || m2 == nil {
		return fmt.Errorf("miner 2 not found")
	}

	m1.ContractNo, m2.ContractNo = m2.ContractNo, m1.ContractNo
	m1.No, m2.No = m2.No, m1.No
	m1.Email, m2.Email = m2.Email, m1.Email

	if err := UpdateMinerResource(m1); err != nil {
		return err
	}
	return UpdateMinerResource(m2)
}
