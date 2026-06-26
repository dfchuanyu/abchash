package contract

import (
	"net/http"
	"strconv"

	"cloud-platform/backend/internal/farm"
	"cloud-platform/backend/internal/modules/rental"
	"github.com/gin-gonic/gin"
)

func getUserID(c *gin.Context) int64 {
	userID, exists := c.Get("user_id")
	if !exists {
		return 0
	}
	switch v := userID.(type) {
	case float64:
		return int64(v)
	case int64:
		return v
	case int:
		return int64(v)
	default:
		return 0
	}
}

// contractID is the real (positive) contract ID after decoding the sign convention:
// negative → rental_contracts, positive → miner_contracts.
func isRentalContractID(id int64) bool { return id < 0 }
func realContractID(id int64) int64 {
	if id < 0 {
		return -id
	}
	return id
}

// RegisterRoutes registers user-facing contract routes (JWT required)
func RegisterRoutes(rg *gin.RouterGroup) {
	rg.GET("", handleListContracts)
	rg.GET("/:id", handleGetContract)
	rg.POST("/:id/set-strategy", handleSetStrategy)
	rg.GET("/:id/mining-status", handleGetMiningStatus)
	rg.GET("/:id/hashrate-curve", handleGetHashrateCurve)
	rg.POST("/:id/shutdown", handleShutdownContract)
	rg.POST("/:id/start", handleStartContract)
}

// RegisterAdminRoutes registers admin contract routes
func RegisterAdminRoutes(rg *gin.RouterGroup) {
	rg.GET("", handleAdminListContracts)
	rg.GET("/:id", handleAdminGetContract)
	rg.PUT("/:id/status", handleAdminUpdateContractStatus)
}

// ===== User handlers =====

func handleListContracts(c *gin.Context) {
	userID := getUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	status := c.Query("status")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	// Fetch hosted miner contracts
	hosted, hostedTotal, err := ListUserContracts(userID, status, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Also fetch rental contracts and convert to the same display format
	rentalContracts := rental.FormatForContractList(userID, status)

	// Merge: hosted first, then rental
	all := make([]interface{}, 0, len(hosted)+len(rentalContracts))
	for _, c := range hosted {
		all = append(all, c)
	}
	for _, rc := range rentalContracts {
		all = append(all, rc)
	}

	c.JSON(http.StatusOK, gin.H{
		"data":      all,
		"total":     hostedTotal + int64(len(rentalContracts)),
		"page":      page,
		"page_size": pageSize,
	})
}

func handleGetContract(c *gin.Context) {
	userID := getUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var ct interface{}
	if isRentalContractID(id) {
		ct, err = GetFormattedRentalContract(userID, realContractID(id))
	} else {
		ct, err = GetUserContract(userID, id)
	}
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": ct})
}

func handleSetStrategy(c *gin.Context) {
	userID := getUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	contractID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid contract id"})
		return
	}

	var req struct {
		StrategyID int64 `json:"strategy_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if isRentalContractID(contractID) {
		err = SetRentalContractStrategy(userID, realContractID(contractID), req.StrategyID)
	} else {
		err = SetContractStrategy(userID, contractID, req.StrategyID)
	}
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "strategy applied"})
}

func handleGetMiningStatus(c *gin.Context) {
	userID := getUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	contractID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var status interface{}
	if isRentalContractID(contractID) {
		status, err = getRentalContractMiningStatus(userID, realContractID(contractID))
	} else {
		status, err = GetContractMiningStatus(userID, contractID)
	}
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": status})
}

func handleGetHashrateCurve(c *gin.Context) {
	userID := getUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	contractID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	hours, _ := strconv.Atoi(c.DefaultQuery("hours", "24"))

	var curve interface{}
	if isRentalContractID(contractID) {
		curve, err = getRentalContractHashrateCurve(userID, realContractID(contractID), hours)
	} else {
		curve, err = GetContractHashrateCurve(userID, contractID, hours)
	}
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": curve})
}

// ===== Admin handlers =====

func handleAdminListContracts(c *gin.Context) {
	status := c.Query("status")
	userIDStr := c.Query("user_id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	var userID int64
	if userIDStr != "" {
		userID, _ = strconv.ParseInt(userIDStr, 10, 64)
	}

	contracts, total, err := ListUserContracts(userID, status, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"data":      contracts,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

func handleAdminGetContract(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	ct, err := GetContractByID(id)
	if err != nil || ct == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "contract not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": ct})
}

func handleAdminUpdateContractStatus(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var req struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ct, err := GetContractByID(id)
	if err != nil || ct == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "contract not found"})
		return
	}

	ct.Status = req.Status
	if err := UpdateContract(ct); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": ct})
}

// ===== 矿机开关机 =====

func handleShutdownContract(c *gin.Context) {
	userID := getUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var req struct {
		Reason string `json:"reason"`
	}
	c.ShouldBindJSON(&req)

	realID := realContractID(id)
	resourceNo := ""
	if isRentalContractID(id) {
		rc, err := rental.GetContractByID(realID)
		if err != nil || rc == nil || rc.UserID != userID {
			c.JSON(http.StatusNotFound, gin.H{"error": "contract not found"})
			return
		}
		resourceNo = rc.ResourceNo
	} else {
		ct, err := GetContractByID(realID)
		if err != nil || ct == nil || ct.UserID != userID {
			c.JSON(http.StatusNotFound, gin.H{"error": "contract not found"})
			return
		}
		resourceNo = ct.ResourceNo
	}
	if resourceNo == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no miner resource assigned"})
		return
	}

	if err := farm.ShutdownMiner(resourceNo, req.Reason); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "shutdown command sent"})
}

func handleStartContract(c *gin.Context) {
	userID := getUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	realID := realContractID(id)
	resourceNo := ""
	if isRentalContractID(id) {
		rc, err := rental.GetContractByID(realID)
		if err != nil || rc == nil || rc.UserID != userID {
			c.JSON(http.StatusNotFound, gin.H{"error": "contract not found"})
			return
		}
		resourceNo = rc.ResourceNo
	} else {
		ct, err := GetContractByID(realID)
		if err != nil || ct == nil || ct.UserID != userID {
			c.JSON(http.StatusNotFound, gin.H{"error": "contract not found"})
			return
		}
		resourceNo = ct.ResourceNo
	}
	if resourceNo == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no miner resource assigned"})
		return
	}

	if err := farm.StartMiner(resourceNo); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "start command sent"})
}
