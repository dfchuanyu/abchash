package miner

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func RegisterSalesBatchAdminRoutes(rg *gin.RouterGroup) {
	sb := rg.Group("/sales-batches")
	{
		sb.GET("", handleListSalesBatches)
		sb.POST("", handleCreateSalesBatch)
		sb.GET("/:id", handleGetSalesBatch)
		sb.PUT("/:id/sell", handleSellBatch)
		sb.PUT("/:id/suspend", handleSuspendBatch)
		sb.PUT("/:id/close", handleCloseBatch)
		sb.PUT("/:id/add-stock", handleAddStock)
	}
}

func handleListSalesBatches(c *gin.Context) {
	minerID, _ := strconv.ParseInt(c.Query("miner_id"), 10, 64)
	status := c.Query("status")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	batches, total, err := GetSalesBatches(minerID, status, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": batches, "total": total})
}

func handleCreateSalesBatch(c *gin.Context) {
	var b SalesBatch
	if err := c.ShouldBindJSON(&b); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	b.Status = "closed"
	b.Stock = b.InitialStock
	if err := CreateSalesBatch(&b); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": b})
}

func handleGetSalesBatch(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	b, err := GetSalesBatchByID(id)
	if err != nil || b == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "batch not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": b})
}

func handleSellBatch(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	b, _ := GetSalesBatchByID(id)
	if b == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "batch not found"})
		return
	}
	b.Status = "selling"
	_ = UpdateSalesBatch(b)
	c.JSON(http.StatusOK, gin.H{"data": b})
}

func handleSuspendBatch(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	b, _ := GetSalesBatchByID(id)
	if b == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "batch not found"})
		return
	}
	b.Status = "for_sale"
	_ = UpdateSalesBatch(b)
	c.JSON(http.StatusOK, gin.H{"data": b})
}

func handleCloseBatch(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	b, _ := GetSalesBatchByID(id)
	if b == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "batch not found"})
		return
	}
	b.Status = "closed"
	_ = UpdateSalesBatch(b)
	c.JSON(http.StatusOK, gin.H{"data": b})
}

func handleAddStock(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var req struct {
		Quantity int `json:"quantity" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	b, _ := GetSalesBatchByID(id)
	if b == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "batch not found"})
		return
	}
	b.Stock += req.Quantity
	b.InitialStock += req.Quantity
	if b.Status == "sold_out" {
		b.Status = "selling"
	}
	_ = UpdateSalesBatch(b)
	c.JSON(http.StatusOK, gin.H{"data": b})
}
