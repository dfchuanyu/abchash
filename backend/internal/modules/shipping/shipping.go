package shipping

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"cloud-platform/backend/internal/shared/db"
	"github.com/gin-gonic/gin"
)

type ShippingRule struct {
	ID             int64     `json:"id" xorm:"'id' pk autoincr"`
	Name           string    `json:"name" xorm:"varchar(100) notnull"`
	FirstGradient  float64   `json:"first_gradient" xorm:"decimal(10,2) default 0"`
	SecondGradient float64   `json:"second_gradient" xorm:"decimal(10,2) default 0"`
	CreatedAt      time.Time `json:"created_at" xorm:"created"`
	UpdatedAt      time.Time `json:"updated_at" xorm:"updated"`
}

func (ShippingRule) TableName() string { return "shipping_rules" }

type Country struct {
	ID             int64     `json:"id" xorm:"'id' pk autoincr"`
	Name           string    `json:"name" xorm:"varchar(100) notnull"`
	Code           string    `json:"code" xorm:"varchar(10) notnull unique"`
	ShippingRuleID *int64    `json:"shipping_rule_id" xorm:"'shipping_rule_id'"`
	CreatedAt      time.Time `json:"created_at" xorm:"created"`
}

func (Country) TableName() string { return "countries" }

// Repository

func GetAllCountries() ([]*Country, error) {
	var list []*Country
	return list, db.Engine().OrderBy("name ASC").Find(&list)
}

func GetCountryByCode(code string) (*Country, error) {
	c := &Country{}
	has, err := db.Engine().Where("code = ?", code).Get(c)
	if err != nil || !has {
		return nil, err
	}
	return c, nil
}

func CreateCountry(c *Country) error {
	_, err := db.Engine().Insert(c)
	return err
}

func GetShippingRuleByID(id int64) (*ShippingRule, error) {
	r := &ShippingRule{}
	has, err := db.Engine().ID(id).Get(r)
	if err != nil || !has {
		return nil, err
	}
	return r, nil
}

func GetAllShippingRules() ([]*ShippingRule, error) {
	var list []*ShippingRule
	return list, db.Engine().Find(&list)
}

func CreateShippingRule(r *ShippingRule) error {
	_, err := db.Engine().Insert(r)
	return err
}

func UpdateShippingRule(r *ShippingRule) error {
	_, err := db.Engine().ID(r.ID).AllCols().Update(r)
	return err
}

// Service

func CalcFreight(countryCode string, totalWeightKg float64) (float64, error) {
	if countryCode == "CN" {
		return 0, nil
	}

	country, err := GetCountryByCode(countryCode)
	if err != nil || country == nil {
		return 0, fmt.Errorf("country not found: %s", countryCode)
	}
	if country.ShippingRuleID == nil {
		return 0, nil
	}

	rule, err := GetShippingRuleByID(*country.ShippingRuleID)
	if err != nil || rule == nil {
		return 0, nil
	}

	if totalWeightKg <= 0.5 {
		return rule.FirstGradient, nil
	}
	extra := (totalWeightKg - 0.5) * 2
	return rule.FirstGradient + rule.SecondGradient*extra, nil
}

// Routes

func RegisterRoutes(rg *gin.RouterGroup) {
	rg.GET("/countries", handleListCountries)
	rg.POST("/countries/freight", handleCalcFreight)
}

func RegisterAdminRoutes(rg *gin.RouterGroup) {
	sr := rg.Group("/shipping-rules")
	{
		sr.GET("", handleListRules)
		sr.POST("", handleCreateRule)
		sr.PUT("/:id", handleUpdateRule)
	}
	cr := rg.Group("/countries")
	{
		cr.GET("", handleAdminListCountries)
		cr.POST("", handleCreateCountry)
	}
}

func handleListCountries(c *gin.Context) {
	list, _ := GetAllCountries()
	c.JSON(http.StatusOK, gin.H{"data": list})
}

func handleCalcFreight(c *gin.Context) {
	var req struct {
		CountryCode string  `json:"country_code" binding:"required"`
		WeightKg    float64 `json:"weight_kg" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	fee, err := CalcFreight(req.CountryCode, req.WeightKg)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"freight": fee, "currency": "USD"}})
}

func handleListRules(c *gin.Context) {
	list, _ := GetAllShippingRules()
	c.JSON(http.StatusOK, gin.H{"data": list})
}

func handleCreateRule(c *gin.Context) {
	var r ShippingRule
	if err := c.ShouldBindJSON(&r); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	_ = CreateShippingRule(&r)
	c.JSON(http.StatusOK, gin.H{"data": r})
}

func handleUpdateRule(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	r, _ := GetShippingRuleByID(id)
	if r == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	if err := c.ShouldBindJSON(r); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	r.ID = id
	_ = UpdateShippingRule(r)
	c.JSON(http.StatusOK, gin.H{"data": r})
}

func handleAdminListCountries(c *gin.Context) {
	list, _ := GetAllCountries()
	c.JSON(http.StatusOK, gin.H{"data": list})
}

func handleCreateCountry(c *gin.Context) {
	var ct Country
	if err := c.ShouldBindJSON(&ct); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	_ = CreateCountry(&ct)
	c.JSON(http.StatusOK, gin.H{"data": ct})
}
