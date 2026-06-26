package contract

import (
	"cloud-platform/backend/internal/shared/db"
)

func CreateMinerGroup(g *MinerGroup) error {
	_, err := db.Engine().Insert(g)
	return err
}

func GetMinerGroupByID(id int64) (*MinerGroup, error) {
	g := &MinerGroup{}
	has, err := db.Engine().ID(id).Get(g)
	if err != nil || !has {
		return nil, err
	}
	return g, nil
}

func GetMinerGroupsByUserID(userID int64) ([]*MinerGroup, error) {
	var groups []*MinerGroup
	return groups, db.Engine().Where("user_id = ?", userID).OrderBy("created_at DESC").Find(&groups)
}

func UpdateMinerGroup(g *MinerGroup) error {
	_, err := db.Engine().ID(g.ID).AllCols().Update(g)
	return err
}

func DeleteMinerGroup(id int64) error {
	_, err := db.Engine().ID(id).Delete(&MinerGroup{})
	return err
}

func AddMinerToGroup(groupID, contractID int64) error {
	existing := &MinerGroupRelation{}
	has, _ := db.Engine().Where("miner_group_id = ? AND contract_id = ?", groupID, contractID).Get(existing)
	if has {
		return nil
	}
	_, err := db.Engine().Insert(&MinerGroupRelation{
		MinerGroupID: groupID,
		ContractID:   contractID,
	})
	return err
}

func RemoveMinerFromGroup(groupID, contractID int64) error {
	_, err := db.Engine().Where("miner_group_id = ? AND contract_id = ?", groupID, contractID).Delete(&MinerGroupRelation{})
	return err
}

func GetGroupContractIDs(groupID int64) ([]int64, error) {
	var relations []*MinerGroupRelation
	if err := db.Engine().Where("miner_group_id = ?", groupID).Find(&relations); err != nil {
		return nil, err
	}
	ids := make([]int64, len(relations))
	for i, r := range relations {
		ids[i] = r.ContractID
	}
	return ids, nil
}

func DeleteGroupRelationsByGroupID(groupID int64) error {
	_, err := db.Engine().Where("miner_group_id = ?", groupID).Delete(&MinerGroupRelation{})
	return err
}
