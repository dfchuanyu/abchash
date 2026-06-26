package farm

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
)

func RegisterAdvancedRoutes(rg *gin.RouterGroup) {
	// IP Rules
	ipRules := rg.Group("/ip-rules")
	{
		ipRules.GET("", handleListIpRules)
		ipRules.POST("", handleCreateIpRule)
		ipRules.DELETE("/:id", handleDeleteIpRule)
	}
	// Miner Frequencies
	freqs := rg.Group("/miner-freqs")
	{
		freqs.GET("", handleListFreqs)
		freqs.POST("", handleCreateFreq)
		freqs.PUT("/:id", handleUpdateFreq)
		freqs.DELETE("/:id", handleDeleteFreq)
	}
	// Exchange
	rg.POST("/miners/exchange-ip", handleExchangeIP)
	rg.POST("/miners/exchange-miner", handleExchangeMiner)
	// Excel export
	rg.GET("/miners/export", handleExportMiners)
}

func handleListIpRules(c *gin.Context) {
	list, _ := GetCorrectIpRules()
	c.JSON(http.StatusOK, gin.H{"data": list})
}

func handleCreateIpRule(c *gin.Context) {
	var r CorrectIpRule
	if err := c.ShouldBindJSON(&r); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := CreateCorrectIpRule(&r); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": r})
}

func handleDeleteIpRule(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	_ = DeleteCorrectIpRule(id)
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func handleListFreqs(c *gin.Context) {
	list, _ := GetMinerFreqs()
	c.JSON(http.StatusOK, gin.H{"data": list})
}

func handleCreateFreq(c *gin.Context) {
	var f MinerFreq
	if err := c.ShouldBindJSON(&f); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	_ = CreateMinerFreq(&f)
	c.JSON(http.StatusOK, gin.H{"data": f})
}

func handleUpdateFreq(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var f MinerFreq
	if err := c.ShouldBindJSON(&f); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	f.ID = id
	_ = UpdateMinerFreq(&f)
	c.JSON(http.StatusOK, gin.H{"data": f})
}

func handleDeleteFreq(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	_ = DeleteMinerFreq(id)
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func handleExchangeIP(c *gin.Context) {
	var req struct {
		MinerID1 int64 `json:"miner_id_1" binding:"required"`
		MinerID2 int64 `json:"miner_id_2" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := ExchangeIP(req.MinerID1, req.MinerID2); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "IPs exchanged"})
}

func handleExchangeMiner(c *gin.Context) {
	var req struct {
		MinerID1 int64 `json:"miner_id_1" binding:"required"`
		MinerID2 int64 `json:"miner_id_2" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := ExchangeMiner(req.MinerID1, req.MinerID2); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "miners exchanged"})
}

func handleExportMiners(c *gin.Context) {
	farmID, _ := strconv.ParseInt(c.Query("farm_id"), 10, 64)
	status := c.Query("status")
	miners, _, _ := GetMinerResources(farmID, status, 1, 10000)

	f := excelize.NewFile()
	sheet := "Miners"
	f.SetSheetName("Sheet1", sheet)

	headers := []string{"ID", "No", "IP", "MAC", "Status", "Farm ID", "Code", "Algo", "GHs5s", "GHsAv", "Contract No", "Email"}
	for i, h := range headers {
		cell := fmt.Sprintf("%c1", 'A'+i)
		f.SetCellValue(sheet, cell, h)
	}

	for row, m := range miners {
		r := row + 2
		f.SetCellValue(sheet, fmt.Sprintf("A%d", r), m.ID)
		f.SetCellValue(sheet, fmt.Sprintf("B%d", r), m.No)
		f.SetCellValue(sheet, fmt.Sprintf("C%d", r), m.IP)
		f.SetCellValue(sheet, fmt.Sprintf("D%d", r), m.MAC)
		f.SetCellValue(sheet, fmt.Sprintf("E%d", r), m.Status)
		f.SetCellValue(sheet, fmt.Sprintf("F%d", r), m.FarmID)
		f.SetCellValue(sheet, fmt.Sprintf("G%d", r), m.Code)
		f.SetCellValue(sheet, fmt.Sprintf("H%d", r), m.MinerAlgo)
		f.SetCellValue(sheet, fmt.Sprintf("I%d", r), m.GHs5s)
		f.SetCellValue(sheet, fmt.Sprintf("J%d", r), m.GHsAv)
		f.SetCellValue(sheet, fmt.Sprintf("K%d", r), m.ContractNo)
		f.SetCellValue(sheet, fmt.Sprintf("L%d", r), m.Email)
	}

	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", "attachment; filename=miners.xlsx")

	if err := f.Write(c.Writer); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	}
}
