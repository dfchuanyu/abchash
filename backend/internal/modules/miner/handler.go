package miner

import (
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"cloud-platform/backend/internal/shared/logger"
	"cloud-platform/backend/internal/shared/storage"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Handler handles miner HTTP requests
type Handler struct {
	service *Service
}

// NewHandler creates a new miner handler
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes 注册公开路由（无需登录）
func RegisterRoutes(r *gin.RouterGroup) {
	service := NewService()
	h := NewHandler(service)

	// 在架矿机
	hosted := r.Group("/hosted")
	{
		hosted.GET("", h.ListHosted)                  // GET /miners/hosted
		hosted.GET("/featured", h.ListFeaturedHosted) // GET /miners/hosted/featured — 首页推荐
		hosted.GET("/:idOrSlug", h.GetHosted)         // GET /miners/hosted/volcminer-d3-batch1
	}

	// 矿机直购
	direct := r.Group("/direct")
	{
		direct.GET("", h.ListDirect)          // GET /miners/direct
		direct.GET("/:idOrSlug", h.GetDirect) // GET /miners/direct/volcminer-d1-mini
	}

	// 矿机基础数据
	r.GET("", h.ListMiners)         // GET /miners
	r.GET("/:idOrSlug", h.GetMiner) // GET /miners/volcminer-d3
}

// RegisterAdminRoutes 注册管理员路由
func RegisterAdminRoutes(r *gin.RouterGroup) {
	service := NewService()
	h := NewHandler(service)

	// 矿机基础数据管理（管理端查看所有数据）
	r.GET("", h.AdminListMiners)           // GET    /admin/miners
	r.GET("/:idOrSlug", h.GetMiner)        // GET    /admin/miners/:idOrSlug
	r.POST("", h.CreateMiner)              // POST   /admin/miners
	r.PUT("/:id", h.UpdateMiner)           // PUT    /admin/miners/1
	r.DELETE("/:id", h.DeleteMiner)        // DELETE /admin/miners/1
	r.POST("/upload-image", h.UploadImage) // POST   /admin/miners/upload-image

	// 在架矿机管理（管理端查看所有数据，含下架）
	hosted := r.Group("/hosted")
	{
		hosted.GET("", h.AdminListHosted)     // GET    /admin/miners/hosted
		hosted.GET("/:idOrSlug", h.GetHosted) // GET    /admin/miners/hosted/:idOrSlug
		hosted.POST("", h.CreateHosted)       // POST   /admin/miners/hosted
		hosted.PUT("/:id", h.UpdateHosted)    // PUT    /admin/miners/hosted/1
		hosted.DELETE("/:id", h.DeleteHosted) // DELETE /admin/miners/hosted/1
	}

	// 矿机直购管理（管理端查看所有数据，含下架）
	direct := r.Group("/direct")
	{
		direct.GET("", h.AdminListDirect)     // GET    /admin/miners/direct
		direct.GET("/:idOrSlug", h.GetDirect) // GET    /admin/miners/direct/:idOrSlug
		direct.POST("", h.CreateDirect)       // POST   /admin/miners/direct
		direct.PUT("/:id", h.UpdateDirect)    // PUT    /admin/miners/direct/1
		direct.DELETE("/:id", h.DeleteDirect) // DELETE /admin/miners/direct/1
	}
}

// ===== 矿机基础数据 API =====

func (h *Handler) ListMiners(c *gin.Context) {
	var query ListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	miners, total, err := h.service.ListMiners(c.Request.Context(), query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取矿机列表失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"miners":    miners,
		"total":     total,
		"page":      query.Page,
		"page_size": query.PageSize,
	})
}

func (h *Handler) GetMiner(c *gin.Context) {
	idOrSlug := c.Param("idOrSlug")
	var m *Miner
	var err error

	if id, parseErr := strconv.ParseInt(idOrSlug, 10, 64); parseErr == nil {
		m, err = h.service.GetMiner(c.Request.Context(), id)
	} else {
		m, err = h.service.GetMinerBySlug(c.Request.Context(), idOrSlug)
	}
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"miner": m})
}

func (h *Handler) CreateMiner(c *gin.Context) {
	var m Miner
	if err := c.ShouldBindJSON(&m); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请填写矿机信息"})
		return
	}
	if err := h.service.CreateMiner(c.Request.Context(), &m); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "矿机创建成功", "miner": m})
}

func (h *Handler) UpdateMiner(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的 ID"})
		return
	}
	var m Miner
	if err := c.ShouldBindJSON(&m); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请填写矿机信息"})
		return
	}
	m.ID = id
	if err := h.service.UpdateMiner(c.Request.Context(), &m); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "矿机更新成功", "miner": m})
}

func (h *Handler) DeleteMiner(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的 ID"})
		return
	}
	if err := h.service.DeleteMiner(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "矿机删除成功"})
}

// ===== 在架矿机 API =====

func (h *Handler) ListHosted(c *gin.Context) {
	var query ListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	items, total, err := h.service.ListHosted(c.Request.Context(), query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取在架矿机列表失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"hosted_miners": items,
		"total":         total,
		"page":          query.Page,
		"page_size":     query.PageSize,
	})
}

func (h *Handler) GetHosted(c *gin.Context) {
	idOrSlug := c.Param("idOrSlug")
	var detail *HostedMinerDetail
	var err error

	if id, parseErr := strconv.ParseInt(idOrSlug, 10, 64); parseErr == nil {
		detail, err = h.service.GetHostedByID(c.Request.Context(), id)
	} else {
		detail, err = h.service.GetHostedBySlug(c.Request.Context(), idOrSlug)
	}
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"hosted_miner": detail})
}

func (h *Handler) CreateHosted(c *gin.Context) {
	var item HostedMiner
	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请填写在架矿机信息"})
		return
	}
	if item.Status == "" {
		item.Status = string(MinerStatusActive)
	}
	if err := h.service.CreateHosted(c.Request.Context(), &item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "在架矿机创建成功", "hosted_miner": item})
}

func (h *Handler) UpdateHosted(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的 ID"})
		return
	}
	var item HostedMiner
	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请填写在架矿机信息"})
		return
	}
	item.ID = id
	if err := h.service.UpdateHosted(c.Request.Context(), &item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "在架矿机更新成功", "hosted_miner": item})
}

func (h *Handler) DeleteHosted(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的 ID"})
		return
	}
	if err := h.service.DeleteHosted(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "在架矿机删除成功"})
}

// ===== 矿机直购 API =====

func (h *Handler) ListDirect(c *gin.Context) {
	var query ListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	items, total, err := h.service.ListDirect(c.Request.Context(), query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取直购矿机列表失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"direct_miners": items,
		"total":         total,
		"page":          query.Page,
		"page_size":     query.PageSize,
	})
}

func (h *Handler) GetDirect(c *gin.Context) {
	idOrSlug := c.Param("idOrSlug")
	var detail *DirectMinerDetail
	var err error

	if id, parseErr := strconv.ParseInt(idOrSlug, 10, 64); parseErr == nil {
		detail, err = h.service.GetDirectByID(c.Request.Context(), id)
	} else {
		detail, err = h.service.GetDirectBySlug(c.Request.Context(), idOrSlug)
	}
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"direct_miner": detail})
}

func (h *Handler) CreateDirect(c *gin.Context) {
	var item DirectMiner
	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请填写直购矿机信息"})
		return
	}
	if item.Status == "" {
		item.Status = string(MinerStatusActive)
	}
	if err := h.service.CreateDirect(c.Request.Context(), &item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "直购矿机创建成功", "direct_miner": item})
}

func (h *Handler) UpdateDirect(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的 ID"})
		return
	}
	var item DirectMiner
	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请填写直购矿机信息"})
		return
	}
	item.ID = id
	if err := h.service.UpdateDirect(c.Request.Context(), &item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "直购矿机更新成功", "direct_miner": item})
}

func (h *Handler) DeleteDirect(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的 ID"})
		return
	}
	if err := h.service.DeleteDirect(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "直购矿机删除成功"})
}

// ===== 首页推荐 API =====

func (h *Handler) ListFeaturedHosted(c *gin.Context) {
	items, err := h.service.ListFeaturedHosted(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取推荐矿机失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"hosted_miners": items,
	})
}

// ===== 矿机图片上传 =====

func (h *Handler) UploadImage(c *gin.Context) {
	file, header, err := c.Request.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请选择图片文件"})
		return
	}
	defer file.Close()

	ext := strings.ToLower(filepath.Ext(header.Filename))
	allowed := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".webp": true}
	if !allowed[ext] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不支持的图片格式，请上传 jpg/png/gif/webp"})
		return
	}

	if header.Size > 10*1024*1024 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "图片大小不能超过 10MB"})
		return
	}

	contentTypeMap := map[string]string{
		".jpg": "image/jpeg", ".jpeg": "image/jpeg",
		".png": "image/png", ".gif": "image/gif", ".webp": "image/webp",
	}
	contentType := contentTypeMap[ext]

	key := storage.GenerateKey("miners", ext)
	url, err := storage.Upload(c.Request.Context(), key, file, contentType)
	if err != nil {
		logger.Error("miner image upload failed", zap.String("key", key), zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "图片上传失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"url": url})
}

// ===== 管理端专用列表 API（ShowAll=true，不过滤下架商品） =====

func (h *Handler) AdminListMiners(c *gin.Context) {
	var query ListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	query.ShowAll = true

	miners, total, err := h.service.ListMiners(c.Request.Context(), query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取矿机列表失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"miners":    miners,
		"total":     total,
		"page":      query.Page,
		"page_size": query.PageSize,
	})
}

func (h *Handler) AdminListHosted(c *gin.Context) {
	var query ListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	query.ShowAll = true

	items, total, err := h.service.ListHosted(c.Request.Context(), query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取在架矿机列表失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"hosted_miners": items,
		"total":         total,
		"page":          query.Page,
		"page_size":     query.PageSize,
	})
}

func (h *Handler) AdminListDirect(c *gin.Context) {
	var query ListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	query.ShowAll = true

	items, total, err := h.service.ListDirect(c.Request.Context(), query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取直购矿机列表失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"direct_miners": items,
		"total":         total,
		"page":          query.Page,
		"page_size":     query.PageSize,
	})
}
