package rental

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes 用户端路由
func RegisterRoutes(rg *gin.RouterGroup) {
	rg.GET("/rentals", handleListRentals)
	rg.GET("/rentals/:slug", handleGetRental)
}

// RegisterAdminRoutes 管理端路由
func RegisterAdminRoutes(rg *gin.RouterGroup) {
	rg.GET("/rentals", handleAdminListRentals)
	rg.POST("/rentals", handleAdminCreateRental)
	rg.PUT("/rentals/:id", handleAdminUpdateRental)
	rg.DELETE("/rentals/:id", handleAdminDeleteRental)
	rg.POST("/rental-contracts/repair-resources", handleRepairRentalResources)
}

func handleListRentals(c *gin.Context) {
	rentalType := c.Query("type")
	list, err := ListActiveRentalDetails(rentalType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if list == nil {
		list = make([]*RentalDetail, 0)
	}
	c.JSON(http.StatusOK, gin.H{"data": list})
}

func handleGetRental(c *gin.Context) {
	slug := c.Param("slug")
	r, base, err := GetMinerRentalBySlug(slug)
	if err != nil || r == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "rental not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"rental": r, "miner": base})
}

func handleAdminListRentals(c *gin.Context) {
	rentalType := c.Query("type")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	list, total, err := AdminListRentals(rentalType, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": list, "total": total, "page": page, "page_size": pageSize})
}

func handleAdminCreateRental(c *gin.Context) {
	var r MinerRental
	if err := c.ShouldBindJSON(&r); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := CreateRental(&r); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": r})
}

func handleAdminUpdateRental(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	existing, err := GetRentalByID(id)
	if err != nil || existing == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	var r MinerRental
	if err := c.ShouldBindJSON(&r); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	r.ID = id
	if err := UpdateRental(&r); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	r2, _ := GetRentalByID(id)
	c.JSON(http.StatusOK, gin.H{"data": r2})
}

func handleAdminDeleteRental(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := DeleteRental(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func handleRepairRentalResources(c *gin.Context) {
	repaired, err := RepairMissingRentalResources()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "repair completed", "repaired": repaired})
}
