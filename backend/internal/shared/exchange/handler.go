package exchange

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(rg *gin.RouterGroup) {
	rg.GET("/exchange-rates", handleGetRates)
}

func handleGetRates(c *gin.Context) {
	if currency := strings.TrimSpace(c.Query("currency")); currency != "" {
		rate, err := GetRate(currency)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": gin.H{"currency": strings.ToUpper(currency), "rate": rate}})
		return
	}

	if currencies := strings.TrimSpace(c.Query("currencies")); currencies != "" {
		parts := strings.Split(currencies, ",")
		rates, err := GetRatesByCurrencies(parts)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": rates})
		return
	}

	rates, err := GetRates()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": rates})
}
