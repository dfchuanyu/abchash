package farm

import "cloud-platform/backend/internal/shared/db"

// ===== MinerGroup =====

func CreateMinerGroup(g *MinerGroup) error {
	_, err := db.Engine().Insert(g)
	return err
}

func UpdateMinerGroup(g *MinerGroup) error {
	_, err := db.Engine().ID(g.ID).AllCols().Update(g)
	return err
}

func DeleteMinerGroup(id int64) error {
	_, err := db.Engine().ID(id).Delete(&MinerGroup{})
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

func GetMinerGroups(farmID int64) ([]*MinerGroup, error) {
	var groups []*MinerGroup
	session := db.Engine().NewSession()
	if farmID > 0 {
		session = session.Where("farm_id = ?", farmID)
	}
	return groups, session.OrderBy("id ASC").Find(&groups)
}

// ===== MinerTag =====

func CreateMinerTag(t *MinerTag) error {
	_, err := db.Engine().Insert(t)
	return err
}

func DeleteMinerTag(id int64) error {
	_, _ = db.Engine().Where("tag_id = ?", id).Delete(&MinerTagRelation{})
	_, err := db.Engine().ID(id).Delete(&MinerTag{})
	return err
}

func GetAllMinerTags() ([]*MinerTag, error) {
	var tags []*MinerTag
	return tags, db.Engine().OrderBy("name ASC").Find(&tags)
}

// ===== MinerTagRelation =====

func SetMinerTags(minerResourceID int64, tagIDs []int64) error {
	_, _ = db.Engine().Where("miner_resource_id = ?", minerResourceID).Delete(&MinerTagRelation{})
	for _, tagID := range tagIDs {
		_, _ = db.Engine().Insert(&MinerTagRelation{
			MinerResourceID: minerResourceID,
			TagID:           tagID,
		})
	}
	return nil
}

func GetMinerTags(minerResourceID int64) ([]*MinerTag, error) {
	var relations []*MinerTagRelation
	if err := db.Engine().Where("miner_resource_id = ?", minerResourceID).Find(&relations); err != nil {
		return nil, err
	}
	if len(relations) == 0 {
		return nil, nil
	}
	tagIDs := make([]int64, len(relations))
	for i, r := range relations {
		tagIDs[i] = r.TagID
	}
	var tags []*MinerTag
	return tags, db.Engine().In("id", tagIDs).Find(&tags)
}

// ===== RackLocation =====

func CreateRackLocation(r *RackLocation) error {
	_, err := db.Engine().Insert(r)
	return err
}

func UpdateRackLocation(r *RackLocation) error {
	_, err := db.Engine().ID(r.ID).AllCols().Update(r)
	return err
}

func DeleteRackLocation(id int64) error {
	_, _ = db.Engine().Where("rack_location_id = ?", id).Delete(&MinerRackSlot{})
	_, err := db.Engine().ID(id).Delete(&RackLocation{})
	return err
}

func GetRackLocationByID(id int64) (*RackLocation, error) {
	r := &RackLocation{}
	has, err := db.Engine().ID(id).Get(r)
	if err != nil || !has {
		return nil, err
	}
	return r, nil
}

func GetRackLocations(farmID int64) ([]*RackLocation, error) {
	var racks []*RackLocation
	session := db.Engine().NewSession()
	if farmID > 0 {
		session = session.Where("farm_id = ?", farmID)
	}
	return racks, session.OrderBy("building, room, row, rack_no").Find(&racks)
}

// ===== MinerRackSlot =====

func SetMinerRackSlot(minerResourceID, rackLocationID int64, slotNumber int) error {
	existing := &MinerRackSlot{}
	has, _ := db.Engine().Where("miner_resource_id = ?", minerResourceID).Get(existing)
	if has {
		existing.RackLocationID = rackLocationID
		existing.SlotNumber = slotNumber
		_, err := db.Engine().ID(existing.ID).AllCols().Update(existing)
		return err
	}
	_, err := db.Engine().Insert(&MinerRackSlot{
		MinerResourceID: minerResourceID,
		RackLocationID:  rackLocationID,
		SlotNumber:      slotNumber,
	})
	return err
}

func RemoveMinerRackSlot(minerResourceID int64) error {
	_, err := db.Engine().Where("miner_resource_id = ?", minerResourceID).Delete(&MinerRackSlot{})
	return err
}

func GetMinerRackSlot(minerResourceID int64) (*MinerRackSlot, error) {
	s := &MinerRackSlot{}
	has, err := db.Engine().Where("miner_resource_id = ?", minerResourceID).Get(s)
	if err != nil || !has {
		return nil, err
	}
	return s, nil
}

func GetRackSlots(rackLocationID int64) ([]*MinerRackSlot, error) {
	var slots []*MinerRackSlot
	return slots, db.Engine().Where("rack_location_id = ?", rackLocationID).OrderBy("slot_number ASC").Find(&slots)
}
