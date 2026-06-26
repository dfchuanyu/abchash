package farm

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// RegisterAlertRoutes registers alert management routes under admin group.
func RegisterAlertRoutes(rg *gin.RouterGroup) {
	alerts := rg.Group("/alerts")
	{
		// Rules
		alerts.GET("/rules", handleListAlertRules)
		alerts.GET("/rules/:id", handleGetAlertRule)
		alerts.POST("/rules", handleCreateAlertRule)
		alerts.PUT("/rules/:id", handleUpdateAlertRule)
		alerts.DELETE("/rules/:id", handleDeleteAlertRule)
		alerts.POST("/rules/:id/toggle", handleToggleAlertRule)

		// Records
		alerts.GET("/records", handleListAlertRecords)
		alerts.GET("/records/:id", handleGetAlertRecord)
		alerts.POST("/records/:id/acknowledge", handleAcknowledgeAlert)
		alerts.POST("/records/:id/resolve", handleResolveAlert)
		alerts.POST("/records/batch_acknowledge", handleBatchAcknowledgeAlerts)
		alerts.POST("/records/batch_resolve", handleBatchResolveAlerts)

		// Stats
		alerts.GET("/stats", handleAlertStats)
	}
}

// ===== Rule handlers =====

func handleListAlertRules(c *gin.Context) {
	rules, err := GetAllAlertRules()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": rules})
}

func handleGetAlertRule(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	rule, err := GetAlertRuleByID(id)
	if err != nil || rule == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "rule not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": rule})
}

func handleCreateAlertRule(c *gin.Context) {
	var rule AlertRule
	if err := c.ShouldBindJSON(&rule); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if rule.Cooldown <= 0 {
		rule.Cooldown = 300
	}
	if rule.Severity == "" {
		rule.Severity = string(AlertSeverityWarning)
	}
	if err := CreateAlertRule(&rule); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": rule})
}

func handleUpdateAlertRule(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	existing, err := GetAlertRuleByID(id)
	if err != nil || existing == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "rule not found"})
		return
	}

	var rule AlertRule
	if err := c.ShouldBindJSON(&rule); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	rule.ID = id
	rule.CreatedAt = existing.CreatedAt
	if err := UpdateAlertRule(&rule); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": rule})
}

func handleDeleteAlertRule(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := DeleteAlertRule(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func handleToggleAlertRule(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	rule, err := GetAlertRuleByID(id)
	if err != nil || rule == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "rule not found"})
		return
	}
	rule.Enabled = !rule.Enabled
	if err := UpdateAlertRule(rule); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": rule})
}

// ===== Record handlers =====

func handleListAlertRecords(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	farmID, _ := strconv.ParseInt(c.Query("farm_id"), 10, 64)
	minerID, _ := strconv.ParseInt(c.Query("miner_id"), 10, 64)

	records, total, err := GetAlertRecords(AlertRecordQuery{
		Status:          c.Query("status"),
		AlertType:       c.Query("alert_type"),
		Severity:        c.Query("severity"),
		FarmID:          farmID,
		MinerResourceID: minerID,
		Page:            page,
		PageSize:        pageSize,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": records, "total": total, "page": page, "page_size": pageSize})
}

func handleGetAlertRecord(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	record, err := GetAlertRecordByID(id)
	if err != nil || record == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "record not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": record})
}

func handleAcknowledgeAlert(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	record, err := GetAlertRecordByID(id)
	if err != nil || record == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "record not found"})
		return
	}
	now := time.Now()
	record.Status = string(AlertStatusAcknowledged)
	record.AcknowledgedAt = &now
	record.AcknowledgedBy = "admin"
	if err := UpdateAlertRecord(record); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": record})
}

func handleResolveAlert(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	record, err := GetAlertRecordByID(id)
	if err != nil || record == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "record not found"})
		return
	}
	now := time.Now()
	record.Status = string(AlertStatusResolved)
	record.ResolvedAt = &now
	if err := UpdateAlertRecord(record); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": record})
}

func handleBatchAcknowledgeAlerts(c *gin.Context) {
	var req struct {
		IDs []int64 `json:"ids" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	now := time.Now()
	success, failed := 0, 0
	for _, id := range req.IDs {
		record, err := GetAlertRecordByID(id)
		if err != nil || record == nil {
			failed++
			continue
		}
		record.Status = string(AlertStatusAcknowledged)
		record.AcknowledgedAt = &now
		record.AcknowledgedBy = "admin"
		if err := UpdateAlertRecord(record); err != nil {
			failed++
		} else {
			success++
		}
	}
	c.JSON(http.StatusOK, gin.H{"success": success, "failed": failed})
}

func handleBatchResolveAlerts(c *gin.Context) {
	var req struct {
		IDs []int64 `json:"ids" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	now := time.Now()
	success, failed := 0, 0
	for _, id := range req.IDs {
		record, err := GetAlertRecordByID(id)
		if err != nil || record == nil {
			failed++
			continue
		}
		record.Status = string(AlertStatusResolved)
		record.ResolvedAt = &now
		if err := UpdateAlertRecord(record); err != nil {
			failed++
		} else {
			success++
		}
	}
	c.JSON(http.StatusOK, gin.H{"success": success, "failed": failed})
}

func handleAlertStats(c *gin.Context) {
	activeCount, _ := GetActiveAlertCount()

	var criticalCount int64
	criticalRecords, _, _ := GetAlertRecords(AlertRecordQuery{
		Status:   string(AlertStatusActive),
		Severity: string(AlertSeverityCritical),
		Page:     1,
		PageSize: 1,
	})
	if criticalRecords != nil {
		criticalCount = int64(len(criticalRecords))
	}

	rules, _ := GetAllAlertRules()
	enabledRules := 0
	for _, r := range rules {
		if r.Enabled {
			enabledRules++
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"active_alerts":   activeCount,
			"critical_alerts": criticalCount,
			"total_rules":     len(rules),
			"enabled_rules":   enabledRules,
		},
	})
}
