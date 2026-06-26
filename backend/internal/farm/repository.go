package farm

import (
	"time"

	"cloud-platform/backend/internal/shared/db"

	"xorm.io/xorm"
)

// ===== MinerBrand =====

func GetAllMinerBrands(status string) ([]*MinerBrand, error) {
	var brands []*MinerBrand
	session := db.Engine().NewSession()
	if status != "" {
		session = session.Where("status = ?", status)
	}
	return brands, session.OrderBy("id ASC").Find(&brands)
}

func GetMinerBrandByID(id int64) (*MinerBrand, error) {
	b := &MinerBrand{}
	has, err := db.Engine().ID(id).Get(b)
	if err != nil || !has {
		return nil, err
	}
	return b, nil
}

func GetMinerBrandByCode(code string) (*MinerBrand, error) {
	b := &MinerBrand{}
	has, err := db.Engine().Where("code = ?", code).Get(b)
	if err != nil || !has {
		return nil, err
	}
	return b, nil
}

func CreateMinerBrand(b *MinerBrand) error {
	_, err := db.Engine().Insert(b)
	return err
}

func UpdateMinerBrand(b *MinerBrand) error {
	_, err := db.Engine().ID(b.ID).AllCols().Update(b)
	return err
}

func DeleteMinerBrand(id int64) error {
	_, err := db.Engine().ID(id).Delete(&MinerBrand{})
	return err
}

func CountMinerResourcesByBrand(brandCode string) (int64, error) {
	return db.Engine().Where("brand = ?", brandCode).Count(&MinerResource{})
}

func SeedDefaultBrands() error {
	defaults := []MinerBrand{
		{
			Code:        "volcminer",
			Name:        "VolcMiner",
			AuthType:    "digest",
			DefaultUser: "root",
			DefaultPass: "root",
			APIProtocol: "cgi",
			DefaultPort: 80,
			Features:    `["reboot","reset","kill_cgminer","clear_refine","led","change_password","upgrade","backup","monitor","network_diag","sync_time","set_silent_reboot","set_no_network"]`,
			Status:      string(MinerBrandActive),
		},
	}
	for _, b := range defaults {
		existing, _ := GetMinerBrandByCode(b.Code)
		if existing == nil {
			if err := CreateMinerBrand(&b); err != nil {
				return err
			}
		}
	}
	return nil
}

// ===== Agent =====

func GetAllAgents(status, region string) ([]*Agent, error) {
	var agents []*Agent
	session := db.Engine().NewSession()
	if status != "" {
		session = session.Where("status = ?", status)
	}
	if region != "" {
		session = session.Where("region = ?", region)
	}
	return agents, session.OrderBy("id ASC").Find(&agents)
}

func GetAgentByID(id int64) (*Agent, error) {
	a := &Agent{}
	has, err := db.Engine().ID(id).Get(a)
	if err != nil || !has {
		return nil, err
	}
	return a, nil
}

func GetAgentByAgentID(agentID string) (*Agent, error) {
	a := &Agent{}
	has, err := db.Engine().Where("agent_id = ?", agentID).Get(a)
	if err != nil || !has {
		return nil, err
	}
	return a, nil
}

func CreateAgent(a *Agent) error {
	_, err := db.Engine().Insert(a)
	return err
}

func UpdateAgent(a *Agent) error {
	_, err := db.Engine().ID(a.ID).AllCols().Update(a)
	return err
}

func DeleteAgent(id int64) error {
	_, err := db.Engine().ID(id).Delete(&Agent{})
	if err == nil {
		db.Engine().Where("agent_id = ?", id).Delete(&AgentFarm{})
	}
	return err
}

func GetAgentByToken(token string) (*Agent, error) {
	a := &Agent{}
	has, err := db.Engine().Where("token = ?", token).Get(a)
	if err != nil || !has {
		return nil, err
	}
	return a, nil
}

// ===== AgentFarm (many-to-many) =====

func GetAgentFarms(agentDBID int64) ([]*Farm, error) {
	var relations []*AgentFarm
	if err := db.Engine().Where("agent_id = ?", agentDBID).Find(&relations); err != nil {
		return nil, err
	}
	if len(relations) == 0 {
		return nil, nil
	}
	farmIDs := make([]int64, len(relations))
	for i, r := range relations {
		farmIDs[i] = r.FarmID
	}
	var farms []*Farm
	return farms, db.Engine().In("id", farmIDs).Find(&farms)
}

func SetAgentFarms(agentDBID int64, farmIDs []int64) error {
	if _, err := db.Engine().Where("agent_id = ?", agentDBID).Delete(&AgentFarm{}); err != nil {
		return err
	}
	for _, fid := range farmIDs {
		if _, err := db.Engine().Insert(&AgentFarm{AgentID: agentDBID, FarmID: fid}); err != nil {
			return err
		}
		f, _ := GetFarmByID(fid)
		if f != nil {
			a, _ := GetAgentByID(agentDBID)
			if a != nil && f.AgentID != a.AgentID {
				f.AgentID = a.AgentID
				_ = UpdateFarm(f)
			}
		}
	}
	return nil
}

func GetFarmIDsByAgentDBID(agentDBID int64) ([]int64, error) {
	var relations []*AgentFarm
	if err := db.Engine().Where("agent_id = ?", agentDBID).Find(&relations); err != nil {
		return nil, err
	}
	ids := make([]int64, len(relations))
	for i, r := range relations {
		ids[i] = r.FarmID
	}
	return ids, nil
}

func DetectOfflineAgents(timeoutSeconds int64) (int64, error) {
	cutoff := time.Now().Add(-time.Duration(timeoutSeconds) * time.Second)
	return db.Engine().
		Where("status = ?", string(AgentStatusOnline)).
		Where("last_heartbeat < ?", cutoff).
		Cols("status", "updated_at").
		Update(&Agent{Status: string(AgentStatusOffline)})
}

func CreateAgentLogs(logs []*AgentLog) error {
	if len(logs) == 0 {
		return nil
	}
	batchSize := 200
	for i := 0; i < len(logs); i += batchSize {
		end := i + batchSize
		if end > len(logs) {
			end = len(logs)
		}
		if _, err := db.Engine().Insert(logs[i:end]); err != nil {
			return err
		}
	}
	return nil
}

func ListAgentLogs(agentID string, limit int, before *time.Time) ([]*AgentLog, error) {
	var logs []*AgentLog
	session := db.Engine().Where("agent_id = ?", agentID)
	if before != nil {
		session = session.Where("created_at < ?", *before)
	}
	if limit > 0 {
		session = session.Limit(limit)
	}
	return logs, session.OrderBy("created_at DESC, id DESC").Find(&logs)
}

func DeleteAgentLogsBefore(cutoff time.Time) (int64, error) {
	return db.Engine().Where("created_at < ?", cutoff).Delete(&AgentLog{})
}

// ===== Farm =====

func GetAllFarms(status string) ([]*Farm, error) {
	var farms []*Farm
	session := db.Engine().Where("deleted_at IS NULL")
	if status != "" {
		session = session.Where("status = ?", status)
	}
	return farms, session.OrderBy("id ASC").Find(&farms)
}

func GetFarmByID(id int64) (*Farm, error) {
	f := &Farm{}
	has, err := db.Engine().ID(id).Where("deleted_at IS NULL").Get(f)
	if err != nil || !has {
		return nil, err
	}
	return f, nil
}

func GetFarmByCode(code string) (*Farm, error) {
	f := &Farm{}
	has, err := db.Engine().Where("code = ? AND deleted_at IS NULL", code).Get(f)
	if err != nil || !has {
		return nil, err
	}
	return f, nil
}

func CreateFarm(f *Farm) error {
	_, err := db.Engine().Insert(f)
	return err
}

func UpdateFarm(f *Farm) error {
	_, err := db.Engine().ID(f.ID).Omit("deleted_at").AllCols().Update(f)
	return err
}

// SoftDeleteFarm marks the farm as deleted and disables any agents exclusively
// assigned to this farm (agents serving other farms are unaffected).
func SoftDeleteFarm(id int64) error {
	session := db.Engine().NewSession()
	defer session.Close()
	if err := session.Begin(); err != nil {
		return err
	}

	now := time.Now()
	if _, err := session.ID(id).Cols("deleted_at", "updated_at").Update(&Farm{DeletedAt: &now, UpdatedAt: now}); err != nil {
		_ = session.Rollback()
		return err
	}

	var relations []*AgentFarm
	if err := session.Where("farm_id = ?", id).Find(&relations); err != nil {
		_ = session.Rollback()
		return err
	}

	if len(relations) > 0 {
		if _, err := session.Where("farm_id = ?", id).Delete(&AgentFarm{}); err != nil {
			_ = session.Rollback()
			return err
		}
		for _, rel := range relations {
			remaining, err := session.Where("agent_id = ?", rel.AgentID).Count(&AgentFarm{})
			if err != nil {
				_ = session.Rollback()
				return err
			}
			if remaining == 0 {
				if _, err := session.ID(rel.AgentID).Cols("status", "updated_at").
					Update(&Agent{Status: string(AgentStatusDisabled)}); err != nil {
					_ = session.Rollback()
					return err
				}
			}
		}
	}

	return session.Commit()
}

// ===== IpRange =====

func GetIpRangesByFarmID(farmID int64) ([]*IpRange, error) {
	var ranges []*IpRange
	return ranges, db.Engine().Where("farm_id = ?", farmID).Find(&ranges)
}

func CreateIpRange(r *IpRange) error {
	_, err := db.Engine().Insert(r)
	return err
}

func DeleteIpRange(id int64) error {
	_, err := db.Engine().ID(id).Delete(&IpRange{})
	return err
}

// ===== MinerResource =====

func GetMinerResourceByNo(no string) (*MinerResource, error) {
	m := &MinerResource{}
	has, err := db.Engine().Where("no = ?", no).Get(m)
	if err != nil || !has {
		return nil, err
	}
	if new5s, newAv, changed := fillGHsFromChainInfo(m.GHs5s, m.GHsAv, m.ChainInfo); changed {
		m.GHs5s, m.GHsAv = new5s, newAv
	}
	return m, nil
}

func GetMinerResourceByID(id int64) (*MinerResource, error) {
	m := &MinerResource{}
	has, err := db.Engine().ID(id).Get(m)
	if err != nil || !has {
		return nil, err
	}
	if new5s, newAv, changed := fillGHsFromChainInfo(m.GHs5s, m.GHsAv, m.ChainInfo); changed {
		m.GHs5s, m.GHsAv = new5s, newAv
	}
	return m, nil
}

func GetMinerResourceByIP(ip string) (*MinerResource, error) {
	m := &MinerResource{}
	has, err := db.Engine().Where("ip = ?", ip).Get(m)
	if err != nil || !has {
		return nil, err
	}
	if new5s, newAv, changed := fillGHsFromChainInfo(m.GHs5s, m.GHsAv, m.ChainInfo); changed {
		m.GHs5s, m.GHsAv = new5s, newAv
	}
	return m, nil
}

func GetMinerResourceByMAC(mac string) (*MinerResource, error) {
	m := &MinerResource{}
	has, err := db.Engine().Where("mac = ?", mac).Get(m)
	if err != nil || !has {
		return nil, err
	}
	if new5s, newAv, changed := fillGHsFromChainInfo(m.GHs5s, m.GHsAv, m.ChainInfo); changed {
		m.GHs5s, m.GHsAv = new5s, newAv
	}
	return m, nil
}

// FindUnboundMiner finds an unbound miner in the given farm.
// Deprecated: use FindUnboundMinerForUpdate with a transaction session instead.
func FindUnboundMiner(farmCode string, minerCode string) (*MinerResource, error) {
	farm, err := GetFarmByCode(farmCode)
	if err != nil || farm == nil {
		return nil, err
	}

	m := &MinerResource{}
	session := db.Engine().Where("status = ?", string(MinerResourceUnbound)).
		Where("farm_id = ?", farm.ID)
	if minerCode != "" {
		session = session.Where("code = ?", minerCode)
	}
	has, err := session.Get(m)
	if err != nil || !has {
		return nil, err
	}
	return m, nil
}

// FindUnboundMinerForUpdate finds an unbound miner within a transaction using
// SELECT ... FOR UPDATE to prevent concurrent allocation of the same miner.
func FindUnboundMinerForUpdate(sess *xorm.Session, farmID int64, minerCode string) (*MinerResource, error) {
	m := &MinerResource{}
	session := sess.Where("status = ?", string(MinerResourceUnbound)).
		Where("farm_id = ?", farmID).
		ForUpdate()
	if minerCode != "" {
		session = session.Where("code = ?", minerCode)
	}
	has, err := session.Get(m)
	if err != nil || !has {
		return nil, err
	}
	return m, nil
}

func GetMinerResources(farmID int64, status string, page, pageSize int) ([]*MinerResource, int64, error) {
	var miners []*MinerResource
	session := db.Engine().NewSession()
	if farmID > 0 {
		session = session.Where("farm_id = ?", farmID)
	}
	if status != "" {
		session = session.Where("status = ?", status)
	}
	total, err := session.OrderBy("id ASC").Limit(pageSize, (page-1)*pageSize).FindAndCount(&miners)
	if err != nil {
		return nil, 0, err
	}
	for _, m := range miners {
		if new5s, newAv, changed := fillGHsFromChainInfo(m.GHs5s, m.GHsAv, m.ChainInfo); changed {
			m.GHs5s, m.GHsAv = new5s, newAv
		}
	}
	return miners, total, nil
}

func CreateMinerResource(m *MinerResource) error {
	_, err := db.Engine().Insert(m)
	return err
}

func UpdateMinerResource(m *MinerResource) error {
	_, err := db.Engine().ID(m.ID).AllCols().Update(m)
	return err
}

func UpdateMinerResourceCols(session *xorm.Session, m *MinerResource, cols ...string) error {
	_, err := session.ID(m.ID).Cols(cols...).Update(m)
	return err
}

// DeleteMinerResourceCascade deletes a miner resource and related records.
// This is intended for admin cleanup of unbound/unassigned miners.
func DeleteMinerResourceCascade(minerResourceID int64) error {
	return db.Transaction(func(session *xorm.Session) error {
		_, _ = session.Where("miner_resource_id = ?", minerResourceID).Delete(&MinerStatus{})
		_, _ = session.Where("miner_resource_id = ?", minerResourceID).Delete(&MinerEvent{})
		_, _ = session.Where("miner_resource_id = ?", minerResourceID).Delete(&ShutdownRecord{})
		_, _ = session.Where("miner_resource_id = ?", minerResourceID).Delete(&AlertRecord{})
		_, _ = session.Where("miner_resource_id = ?", minerResourceID).Delete(&MinerTagRelation{})
		_, _ = session.Where("miner_resource_id = ?", minerResourceID).Delete(&MinerRackSlot{})
		_, err := session.ID(minerResourceID).Delete(&MinerResource{})
		return err
	})
}

// ===== MinerStatus =====

func CreateMinerStatus(s *MinerStatus) error {
	_, err := db.Engine().Insert(s)
	return err
}

func GetMinerStatusHistory(minerResourceID int64, limit int) ([]*MinerStatus, error) {
	var statuses []*MinerStatus
	return statuses, db.Engine().Where("miner_resource_id = ?", minerResourceID).
		OrderBy("created_at DESC").Limit(limit).Find(&statuses)
}

func GetMinerStatusHistoryPaged(minerResourceID int64, page, pageSize int) ([]*MinerStatus, int64, error) {
	var statuses []*MinerStatus
	total, err := db.Engine().Where("miner_resource_id = ?", minerResourceID).
		OrderBy("created_at DESC").Limit(pageSize, (page-1)*pageSize).FindAndCount(&statuses)
	return statuses, total, err
}

func DeleteOldMinerStatuses(daysBefore int) (int64, error) {
	return db.Engine().Where("created_at < DATE_SUB(NOW(), INTERVAL ? DAY)", daysBefore).
		Delete(&MinerStatus{})
}

// ===== MinerEvent =====

func CreateMinerEvent(e *MinerEvent) error {
	_, err := db.Engine().Insert(e)
	return err
}

func GetMinerEvents(minerResourceID int64, page, pageSize int) ([]*MinerEvent, int64, error) {
	var events []*MinerEvent
	total, err := db.Engine().Where("miner_resource_id = ?", minerResourceID).
		OrderBy("created_at DESC").Limit(pageSize, (page-1)*pageSize).FindAndCount(&events)
	return events, total, err
}

// ===== MinerBit =====

func GetMinerBit(algo, code string) (*MinerBit, error) {
	m := &MinerBit{}
	has, err := db.Engine().Where("algo = ?", algo).
		Where("code LIKE ?", "%"+code+"%").
		OrderBy("version DESC").Get(m)
	if err != nil || !has {
		return nil, err
	}
	return m, nil
}

func GetAllMinerBits() ([]*MinerBit, error) {
	var bits []*MinerBit
	return bits, db.Engine().OrderBy("algo, version DESC").Find(&bits)
}

func CreateMinerBit(b *MinerBit) error {
	_, err := db.Engine().Insert(b)
	return err
}

// ===== Rootfs =====

func GetAllRootfs() ([]*Rootfs, error) {
	var list []*Rootfs
	return list, db.Engine().OrderBy("version DESC").Find(&list)
}

func CreateRootfs(r *Rootfs) error {
	_, err := db.Engine().Insert(r)
	return err
}

// ===== ScanTask =====

func CreateScanTask(t *ScanTask) error {
	_, err := db.Engine().Insert(t)
	return err
}

func GetScanTaskByID(id int64) (*ScanTask, error) {
	t := &ScanTask{}
	has, err := db.Engine().ID(id).Get(t)
	if err != nil || !has {
		return nil, err
	}
	return t, nil
}

func GetScanTasks(farmID int64, page, pageSize int) ([]*ScanTask, int64, error) {
	var tasks []*ScanTask
	session := db.Engine().NewSession()
	if farmID > 0 {
		session = session.Where("farm_id = ?", farmID)
	}
	total, err := session.OrderBy("id DESC").Limit(pageSize, (page-1)*pageSize).FindAndCount(&tasks)
	return tasks, total, err
}

func UpdateScanTask(t *ScanTask) error {
	_, err := db.Engine().ID(t.ID).AllCols().Update(t)
	return err
}

func CreateScanResult(r *ScanResult) error {
	_, err := db.Engine().Insert(r)
	return err
}

func GetScanResults(taskID int64) ([]*ScanResult, error) {
	var results []*ScanResult
	return results, db.Engine().Where("scan_task_id = ?", taskID).Find(&results)
}

func CountScanResults(taskID int64) (int64, error) {
	return db.Engine().Where("scan_task_id = ?", taskID).Count(&ScanResult{})
}

// ===== ShutdownRecord =====

func CreateShutdownRecord(r *ShutdownRecord) error {
	_, err := db.Engine().Insert(r)
	return err
}

func GetShutdownRecords(minerResourceID int64) ([]*ShutdownRecord, error) {
	var records []*ShutdownRecord
	return records, db.Engine().Where("miner_resource_id = ?", minerResourceID).OrderBy("created_at DESC").Find(&records)
}

// ===== AgentVersion =====

func ListAgentVersions() ([]*AgentVersion, error) {
	var versions []*AgentVersion
	return versions, db.Engine().OrderBy("version DESC, platform ASC").Find(&versions)
}

func GetAgentVersionByID(id int64) (*AgentVersion, error) {
	v := &AgentVersion{}
	has, err := db.Engine().ID(id).Get(v)
	if err != nil || !has {
		return nil, err
	}
	return v, nil
}

func GetAgentVersionByVersionPlatform(version, platform string) (*AgentVersion, error) {
	v := &AgentVersion{}
	has, err := db.Engine().Where("version = ? AND platform = ?", version, platform).Get(v)
	if err != nil || !has {
		return nil, err
	}
	return v, nil
}

func CreateAgentVersion(v *AgentVersion) error {
	_, err := db.Engine().Insert(v)
	return err
}

func UpdateAgentVersion(v *AgentVersion) error {
	_, err := db.Engine().ID(v.ID).AllCols().Update(v)
	return err
}

func DeleteAgentVersion(id int64) error {
	_, err := db.Engine().ID(id).Delete(&AgentVersion{})
	return err
}

// ===== AgentUpgradeTask =====

func CreateAgentUpgradeTask(t *AgentUpgradeTask) error {
	_, err := db.Engine().Insert(t)
	return err
}

func UpdateAgentUpgradeTask(t *AgentUpgradeTask) error {
	_, err := db.Engine().ID(t.ID).Cols("status", "error_msg", "updated_at").Update(t)
	return err
}

func GetAgentUpgradeTaskByID(id int64) (*AgentUpgradeTask, error) {
	t := &AgentUpgradeTask{}
	has, err := db.Engine().ID(id).Get(t)
	if err != nil || !has {
		return nil, err
	}
	return t, nil
}

func ListAgentUpgradeTasks(agentDBID int64) ([]*AgentUpgradeTask, error) {
	var tasks []*AgentUpgradeTask
	return tasks, db.Engine().Where("agent_db_id = ?", agentDBID).OrderBy("created_at DESC").Limit(50).Find(&tasks)
}

func GetPendingUpgradeTasksForAgent(agentID string) ([]*AgentUpgradeTask, error) {
	var tasks []*AgentUpgradeTask
	return tasks, db.Engine().Where("agent_id = ? AND status = ?", agentID, string(UpgradeStatusPending)).OrderBy("created_at ASC").Find(&tasks)
}

// CountMinerResourcesByFarmAndCode returns total miners (any status) in a farm matching the code.
func CountMinerResourcesByFarmAndCode(farmID int64, minerCode string) (int64, error) {
	session := db.Engine().Where("farm_id = ?", farmID)
	if minerCode != "" {
		session = session.Where("code = ?", minerCode)
	}
	return session.Count(&MinerResource{})
}

// CountUnboundMiners returns the number of unbound miners in a farm matching the given code (model).
// If minerCode is empty, counts all unbound miners in the farm.
func CountUnboundMiners(farmID int64, minerCode string) (int64, error) {
	session := db.Engine().Where("status = ?", string(MinerResourceUnbound)).
		Where("farm_id = ?", farmID)
	if minerCode != "" {
		session = session.Where("code = ?", minerCode)
	}
	return session.Count(&MinerResource{})
}

// FindFarmsWithUnboundMiner returns all farms that have at least one unbound miner
// matching the given code. Used for cross-farm fallback distribution.
func FindFarmsWithUnboundMiner(minerCode string, excludeFarmID int64) ([]*Farm, error) {
	var farmIDs []int64
	session := db.Engine().Table("farm_miner_resources").
		Select("DISTINCT farm_id").
		Where("status = ?", string(MinerResourceUnbound)).
		Where("farm_id != ?", excludeFarmID)
	if minerCode != "" {
		session = session.Where("code = ?", minerCode)
	}
	if err := session.Find(&farmIDs); err != nil {
		return nil, err
	}
	if len(farmIDs) == 0 {
		return nil, nil
	}
	var farms []*Farm
	return farms, db.Engine().In("id", farmIDs).Where("deleted_at IS NULL").Find(&farms)
}
