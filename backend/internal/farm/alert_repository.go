package farm

import "cloud-platform/backend/internal/shared/db"

// ===== AlertRule =====

func CreateAlertRule(r *AlertRule) error {
	_, err := db.Engine().Insert(r)
	return err
}

func UpdateAlertRule(r *AlertRule) error {
	_, err := db.Engine().ID(r.ID).AllCols().Update(r)
	return err
}

func DeleteAlertRule(id int64) error {
	_, err := db.Engine().ID(id).Delete(&AlertRule{})
	return err
}

func GetAlertRuleByID(id int64) (*AlertRule, error) {
	r := &AlertRule{}
	has, err := db.Engine().ID(id).Get(r)
	if err != nil || !has {
		return nil, err
	}
	return r, nil
}

func GetAllAlertRules() ([]*AlertRule, error) {
	var rules []*AlertRule
	return rules, db.Engine().OrderBy("id ASC").Find(&rules)
}

func GetEnabledAlertRules() ([]*AlertRule, error) {
	var rules []*AlertRule
	return rules, db.Engine().Where("enabled = ?", true).OrderBy("id ASC").Find(&rules)
}

func GetAlertRulesByType(ruleType string) ([]*AlertRule, error) {
	var rules []*AlertRule
	return rules, db.Engine().Where("type = ? AND enabled = ?", ruleType, true).Find(&rules)
}

// ===== AlertRecord =====

func CreateAlertRecord(r *AlertRecord) error {
	_, err := db.Engine().Insert(r)
	return err
}

func UpdateAlertRecord(r *AlertRecord) error {
	_, err := db.Engine().ID(r.ID).AllCols().Update(r)
	return err
}

func GetAlertRecordByID(id int64) (*AlertRecord, error) {
	r := &AlertRecord{}
	has, err := db.Engine().ID(id).Get(r)
	if err != nil || !has {
		return nil, err
	}
	return r, nil
}

func GetAlertRecords(params AlertRecordQuery) ([]*AlertRecord, int64, error) {
	var records []*AlertRecord
	session := db.Engine().NewSession()
	if params.Status != "" {
		session = session.Where("status = ?", params.Status)
	}
	if params.AlertType != "" {
		session = session.Where("alert_type = ?", params.AlertType)
	}
	if params.Severity != "" {
		session = session.Where("severity = ?", params.Severity)
	}
	if params.FarmID > 0 {
		session = session.Where("farm_id = ?", params.FarmID)
	}
	if params.MinerResourceID > 0 {
		session = session.Where("miner_resource_id = ?", params.MinerResourceID)
	}
	total, err := session.OrderBy("id DESC").
		Limit(params.PageSize, (params.Page-1)*params.PageSize).
		FindAndCount(&records)
	return records, total, err
}

type AlertRecordQuery struct {
	Status          string
	AlertType       string
	Severity        string
	FarmID          int64
	MinerResourceID int64
	Page            int
	PageSize        int
}

func GetActiveAlertCount() (int64, error) {
	return db.Engine().Where("status = ?", string(AlertStatusActive)).Count(&AlertRecord{})
}

func GetRecentAlertByRuleAndMiner(ruleID, minerResourceID int64, cooldownSeconds int) (*AlertRecord, error) {
	r := &AlertRecord{}
	has, err := db.Engine().
		Where("rule_id = ? AND miner_resource_id = ? AND created_at > DATE_SUB(NOW(), INTERVAL ? SECOND)",
			ruleID, minerResourceID, cooldownSeconds).
		OrderBy("id DESC").
		Get(r)
	if err != nil || !has {
		return nil, err
	}
	return r, nil
}

func GetRecentAlertByRuleAndAgent(ruleID int64, agentID string, cooldownSeconds int) (*AlertRecord, error) {
	r := &AlertRecord{}
	has, err := db.Engine().
		Where("rule_id = ? AND agent_id = ? AND created_at > DATE_SUB(NOW(), INTERVAL ? SECOND)",
			ruleID, agentID, cooldownSeconds).
		OrderBy("id DESC").
		Get(r)
	if err != nil || !has {
		return nil, err
	}
	return r, nil
}

func ResolveAlertsForMiner(minerResourceID int64, alertType string) (int64, error) {
	return db.Engine().
		Where("miner_resource_id = ? AND alert_type = ? AND status = ?",
			minerResourceID, alertType, string(AlertStatusActive)).
		Cols("status", "resolved_at").
		Update(&AlertRecord{Status: string(AlertStatusResolved)})
}

func CleanOldAlertRecords(daysBefore int) (int64, error) {
	return db.Engine().
		Where("created_at < DATE_SUB(NOW(), INTERVAL ? DAY) AND status != ?",
			daysBefore, string(AlertStatusActive)).
		Delete(&AlertRecord{})
}
