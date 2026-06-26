package farm

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// RegisterGroupRoutes registers miner group, tag, and rack routes under admin group.
func RegisterGroupRoutes(rg *gin.RouterGroup) {
	// Groups
	groups := rg.Group("/miner-groups")
	{
		groups.GET("", handleListMinerGroups)
		groups.POST("", handleCreateMinerGroup)
		groups.PUT("/:id", handleUpdateMinerGroup)
		groups.DELETE("/:id", handleDeleteMinerGroup)
	}

	// Tags
	tags := rg.Group("/miner-tags")
	{
		tags.GET("", handleListMinerTags)
		tags.POST("", handleCreateMinerTag)
		tags.DELETE("/:id", handleDeleteMinerTag)
	}

	// Miner tag assignment
	rg.POST("/miners/:id/tags", handleSetMinerTagsEndpoint)
	rg.GET("/miners/:id/tags", handleGetMinerTagsEndpoint)

	// Rack locations
	racks := rg.Group("/racks")
	{
		racks.GET("", handleListRackLocations)
		racks.POST("", handleCreateRackLocation)
		racks.PUT("/:id", handleUpdateRackLocation)
		racks.DELETE("/:id", handleDeleteRackLocation)
		racks.GET("/:id/slots", handleGetRackSlots)
	}

	// Miner rack slot
	rg.POST("/miners/:id/rack", handleSetMinerRackSlot)
	rg.DELETE("/miners/:id/rack", handleRemoveMinerRackSlot)
	rg.GET("/miners/:id/rack", handleGetMinerRackSlotEndpoint)
}

// ===== MinerGroup handlers =====

func handleListMinerGroups(c *gin.Context) {
	farmID, _ := strconv.ParseInt(c.Query("farm_id"), 10, 64)
	groups, err := GetMinerGroups(farmID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": groups})
}

func handleCreateMinerGroup(c *gin.Context) {
	var g MinerGroup
	if err := c.ShouldBindJSON(&g); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := CreateMinerGroup(&g); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": g})
}

func handleUpdateMinerGroup(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	existing, err := GetMinerGroupByID(id)
	if err != nil || existing == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "group not found"})
		return
	}
	var g MinerGroup
	if err := c.ShouldBindJSON(&g); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	g.ID = id
	g.CreatedAt = existing.CreatedAt
	if err := UpdateMinerGroup(&g); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": g})
}

func handleDeleteMinerGroup(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := DeleteMinerGroup(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

// ===== MinerTag handlers =====

func handleListMinerTags(c *gin.Context) {
	tags, err := GetAllMinerTags()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": tags})
}

func handleCreateMinerTag(c *gin.Context) {
	var t MinerTag
	if err := c.ShouldBindJSON(&t); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := CreateMinerTag(&t); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": t})
}

func handleDeleteMinerTag(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := DeleteMinerTag(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func handleSetMinerTagsEndpoint(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var req struct {
		TagIDs []int64 `json:"tag_ids"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := SetMinerTags(id, req.TagIDs); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "tags updated"})
}

func handleGetMinerTagsEndpoint(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	tags, err := GetMinerTags(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": tags})
}

// ===== RackLocation handlers =====

func handleListRackLocations(c *gin.Context) {
	farmID, _ := strconv.ParseInt(c.Query("farm_id"), 10, 64)
	racks, err := GetRackLocations(farmID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": racks})
}

func handleCreateRackLocation(c *gin.Context) {
	var r RackLocation
	if err := c.ShouldBindJSON(&r); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if r.SlotCount <= 0 {
		r.SlotCount = 42
	}
	if err := CreateRackLocation(&r); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": r})
}

func handleUpdateRackLocation(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	existing, err := GetRackLocationByID(id)
	if err != nil || existing == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "rack not found"})
		return
	}
	var r RackLocation
	if err := c.ShouldBindJSON(&r); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	r.ID = id
	r.CreatedAt = existing.CreatedAt
	if err := UpdateRackLocation(&r); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": r})
}

func handleDeleteRackLocation(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := DeleteRackLocation(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func handleGetRackSlots(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	slots, err := GetRackSlots(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	type slotInfo struct {
		MinerRackSlot
		Miner *MinerResource `json:"miner,omitempty"`
	}
	result := make([]slotInfo, 0, len(slots))
	for _, s := range slots {
		info := slotInfo{MinerRackSlot: *s}
		m, _ := GetMinerResourceByID(s.MinerResourceID)
		if m != nil {
			info.Miner = m
		}
		result = append(result, info)
	}
	c.JSON(http.StatusOK, gin.H{"data": result})
}

func handleSetMinerRackSlot(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var req struct {
		RackLocationID int64 `json:"rack_location_id" binding:"required"`
		SlotNumber     int   `json:"slot_number" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := SetMinerRackSlot(id, req.RackLocationID, req.SlotNumber); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "rack slot updated"})
}

func handleRemoveMinerRackSlot(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := RemoveMinerRackSlot(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "removed"})
}

func handleGetMinerRackSlotEndpoint(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	slot, _ := GetMinerRackSlot(id)
	if slot == nil {
		c.JSON(http.StatusOK, gin.H{"data": nil})
		return
	}
	rack, _ := GetRackLocationByID(slot.RackLocationID)
	c.JSON(http.StatusOK, gin.H{"data": slot, "rack": rack})
}
