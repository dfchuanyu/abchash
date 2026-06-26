package contract

import (
	"net/http"
	"strconv"

	"cloud-platform/backend/internal/farm"
	"cloud-platform/backend/internal/modules/miner"
	"cloud-platform/backend/internal/modules/strategy"
	"github.com/gin-gonic/gin"
)

func RegisterGroupRoutes(rg *gin.RouterGroup) {
	g := rg.Group("/miner-groups")
	{
		g.GET("", handleListGroups)
		g.POST("", handleCreateGroup)
		g.PUT("/:id", handleUpdateGroup)
		g.DELETE("/:id", handleDeleteGroup)
		g.POST("/:id/add-miner", handleAddMinerToGroup)
		g.POST("/:id/remove-miner", handleRemoveMinerFromGroup)
		g.POST("/:id/set-strategy", handleSetGroupStrategy)
		g.GET("/:id/hashrate", handleGroupHashrate)
	}
}

func handleListGroups(c *gin.Context) {
	userID := getUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	groups, err := GetMinerGroupsByUserID(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	type GroupWithCount struct {
		*MinerGroup
		MinerCount int `json:"miner_count"`
	}
	result := make([]GroupWithCount, 0, len(groups))
	for _, g := range groups {
		ids, _ := GetGroupContractIDs(g.ID)
		result = append(result, GroupWithCount{MinerGroup: g, MinerCount: len(ids)})
	}
	c.JSON(http.StatusOK, gin.H{"data": result})
}

func handleCreateGroup(c *gin.Context) {
	userID := getUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	var req struct {
		Name string `json:"name" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	group := &MinerGroup{UserID: userID, Name: req.Name}
	if err := CreateMinerGroup(group); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": group})
}

func handleUpdateGroup(c *gin.Context) {
	userID := getUserID(c)
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	g, err := GetMinerGroupByID(id)
	if err != nil || g == nil || g.UserID != userID {
		c.JSON(http.StatusNotFound, gin.H{"error": "group not found"})
		return
	}
	var req struct {
		Name string `json:"name" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	g.Name = req.Name
	if err := UpdateMinerGroup(g); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": g})
}

func handleDeleteGroup(c *gin.Context) {
	userID := getUserID(c)
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	g, err := GetMinerGroupByID(id)
	if err != nil || g == nil || g.UserID != userID {
		c.JSON(http.StatusNotFound, gin.H{"error": "group not found"})
		return
	}
	_ = DeleteGroupRelationsByGroupID(id)
	_ = DeleteMinerGroup(id)
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func handleAddMinerToGroup(c *gin.Context) {
	userID := getUserID(c)
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	g, err := GetMinerGroupByID(id)
	if err != nil || g == nil || g.UserID != userID {
		c.JSON(http.StatusNotFound, gin.H{"error": "group not found"})
		return
	}
	var req struct {
		ContractID int64 `json:"contract_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ct, _ := GetContractByID(req.ContractID)
	if ct == nil || ct.UserID != userID {
		c.JSON(http.StatusBadRequest, gin.H{"error": "contract not found"})
		return
	}
	if err := AddMinerToGroup(id, req.ContractID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "added"})
}

func handleRemoveMinerFromGroup(c *gin.Context) {
	userID := getUserID(c)
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	g, err := GetMinerGroupByID(id)
	if err != nil || g == nil || g.UserID != userID {
		c.JSON(http.StatusNotFound, gin.H{"error": "group not found"})
		return
	}
	var req struct {
		ContractID int64 `json:"contract_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	_ = RemoveMinerFromGroup(id, req.ContractID)
	c.JSON(http.StatusOK, gin.H{"message": "removed"})
}

func handleSetGroupStrategy(c *gin.Context) {
	userID := getUserID(c)
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	g, err := GetMinerGroupByID(id)
	if err != nil || g == nil || g.UserID != userID {
		c.JSON(http.StatusNotFound, gin.H{"error": "group not found"})
		return
	}
	var req struct {
		StrategyID int64 `json:"strategy_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	s, err := strategy.GetStrategyByID(req.StrategyID)
	if err != nil || s == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "strategy not found"})
		return
	}
	if s.UserID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "strategy does not belong to you"})
		return
	}

	g.StrategyID = &req.StrategyID
	_ = UpdateMinerGroup(g)

	minerConf := s.BuildMinerConf()
	contractIDs, _ := GetGroupContractIDs(id)
	var successCount, failCount int
	for _, cid := range contractIDs {
		ct, _ := GetContractByID(cid)
		if ct == nil || ct.ResourceNo == "" {
			continue
		}
		ct.StrategyID = &req.StrategyID
		_ = UpdateContract(ct)

		u, _ := getUserByID(ct.UserID)
		email := ""
		if u != nil {
			email = u.Email
		}
		if err := farm.SetMinerStrategy(&farm.SetStrategyRequest{
			No:       ct.ResourceNo,
			Email:    email,
			Strategy: minerConf,
		}); err != nil {
			failCount++
		} else {
			successCount++
		}
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "strategy applied to group",
		"success": successCount,
		"failed":  failCount,
	})
}

func handleGroupHashrate(c *gin.Context) {
	userID := getUserID(c)
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	g, err := GetMinerGroupByID(id)
	if err != nil || g == nil || g.UserID != userID {
		c.JSON(http.StatusNotFound, gin.H{"error": "group not found"})
		return
	}

	contractIDs, _ := GetGroupContractIDs(id)
	var totalGHs5s, totalGHsAv float64
	var contracts []*miner.MinerContract
	for _, cid := range contractIDs {
		ct, _ := GetContractByID(cid)
		if ct == nil {
			continue
		}
		contracts = append(contracts, ct)
		if ct.ResourceNo != "" {
			minerStatus, err := farm.GetMinerCurrentStatus(ct.ResourceNo)
			if err == nil && minerStatus != nil {
				totalGHs5s += minerStatus.GHs5s
				totalGHsAv += minerStatus.GHsAv
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"total_ghs5s": totalGHs5s,
			"total_ghsav": totalGHsAv,
			"miners":      len(contracts),
		},
	})
}
