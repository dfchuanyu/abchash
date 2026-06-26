package resource

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// Handler handles resource requests
type Handler struct {
	service *Service
}

// NewHandler creates a new resource handler
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes 注册前台用户路由
func RegisterRoutes(r *gin.RouterGroup) {
	service := NewService()
	h := NewHandler(service)

	r.GET("", h.ListResources)
	r.GET("/:id", h.GetResource)
	r.GET("/available", h.ListAvailableResources)
}

// RegisterAdminRoutes 注册后台管理路由
func RegisterAdminRoutes(r *gin.RouterGroup) {
	service := NewService()
	h := NewHandler(service)

	r.GET("", h.AdminListResources)     // GET    /admin/resources — 查看所有资源（含离线/维护）
	r.GET("/:id", h.GetResource)        // GET    /admin/resources/:id
	r.POST("", h.AdminCreateResource)   // POST   /admin/resources
	r.PUT("/:id", h.AdminUpdateResource)  // PUT  /admin/resources/:id
	r.DELETE("/:id", h.AdminDeleteResource) // DELETE /admin/resources/:id
}

// ListResourcesQuery represents list resources query params
type ListResourcesQuery struct {
	Page     int    `form:"page,default=1"`
	PageSize int    `form:"page_size,default=20"`
	GPUModel string `form:"gpu_model"`
	Region   string `form:"region"`
	Status   string `form:"status"`
	ShowAll  bool   `form:"-"` // 管理端使用：true 时不过滤离线/维护资源
}

// ===== 前台用户 Handlers =====

// ListResources 前台列表（默认只显示可用资源）
func (h *Handler) ListResources(c *gin.Context) {
	var query ListResourcesQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resources, total, err := h.service.List(c.Request.Context(), query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"resources": resources,
		"total":     total,
		"page":      query.Page,
		"page_size": query.PageSize,
	})
}

// GetResource gets a resource by ID
func (h *Handler) GetResource(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid resource id"})
		return
	}

	resource, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "resource not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"resource": resource})
}

// ListAvailableResources lists available resources
func (h *Handler) ListAvailableResources(c *gin.Context) {
	var query ListResourcesQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	query.Status = string(ResourceStatusAvailable)

	resources, total, err := h.service.List(c.Request.Context(), query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"resources": resources,
		"total":     total,
		"page":      query.Page,
		"page_size": query.PageSize,
	})
}

// ===== 后台管理 Handlers =====

// AdminListResources 管理端列表（显示所有状态的资源）
func (h *Handler) AdminListResources(c *gin.Context) {
	var query ListResourcesQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	query.ShowAll = true

	resources, total, err := h.service.List(c.Request.Context(), query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"resources": resources,
		"total":     total,
		"page":      query.Page,
		"page_size": query.PageSize,
	})
}

// AdminCreateResourceRequest represents a create resource request
type AdminCreateResourceRequest struct {
	Name         string  `json:"name" binding:"required"`
	GPUModel     string  `json:"gpu_model" binding:"required"`
	GPUCount     int     `json:"gpu_count" binding:"required"`
	GPUMemory    int     `json:"gpu_memory" binding:"required"`
	CPUCores     int     `json:"cpu_cores" binding:"required"`
	Memory       int     `json:"memory" binding:"required"`
	Storage      int     `json:"storage" binding:"required"`
	PricePerHour float64 `json:"price_per_hour" binding:"required"`
	Region       string  `json:"region"`
	NodeID       string  `json:"node_id"`
}

// AdminCreateResource creates a resource
func (h *Handler) AdminCreateResource(c *gin.Context) {
	var req AdminCreateResourceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	r := &Resource{
		Name:         req.Name,
		GPUModel:     req.GPUModel,
		GPUCount:     req.GPUCount,
		GPUMemory:    req.GPUMemory,
		CPUCores:     req.CPUCores,
		Memory:       req.Memory,
		Storage:      req.Storage,
		PricePerHour: req.PricePerHour,
		Region:       req.Region,
		NodeID:       req.NodeID,
		Status:       string(ResourceStatusAvailable),
	}

	if err := h.service.Create(c.Request.Context(), r); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"resource": r})
}

// AdminUpdateResource updates a resource
func (h *Handler) AdminUpdateResource(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的 ID"})
		return
	}

	var req AdminCreateResourceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	r, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil || r == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "资源不存在"})
		return
	}

	r.Name = req.Name
	r.GPUModel = req.GPUModel
	r.GPUCount = req.GPUCount
	r.GPUMemory = req.GPUMemory
	r.CPUCores = req.CPUCores
	r.Memory = req.Memory
	r.Storage = req.Storage
	r.PricePerHour = req.PricePerHour
	r.Region = req.Region
	r.NodeID = req.NodeID

	if err := h.service.UpdateResource(c.Request.Context(), r); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"resource": r})
}

// AdminDeleteResource deletes a resource
func (h *Handler) AdminDeleteResource(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的 ID"})
		return
	}

	if err := h.service.DeleteResource(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "资源已删除"})
}
