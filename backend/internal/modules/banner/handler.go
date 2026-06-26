package banner

import (
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"cloud-platform/backend/internal/shared/storage"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	repo *Repository
}

func NewHandler() *Handler {
	return &Handler{repo: &Repository{}}
}

// ========== Public ==========

func RegisterPublicRoutes(r *gin.RouterGroup) {
	h := NewHandler()
	r.GET("/banners", h.ListPublic)
}

func (h *Handler) ListPublic(c *gin.Context) {
	position := c.DefaultQuery("position", "")
	banners, err := h.repo.ListEnabled(position)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取 Banner 失败: " + err.Error()})
		return
	}
	if banners == nil {
		banners = []Banner{}
	}
	c.JSON(http.StatusOK, gin.H{"data": banners})
}

// ========== Admin ==========

func RegisterAdminRoutes(r *gin.RouterGroup) {
	h := NewHandler()
	g := r.Group("/banners")
	g.GET("", h.AdminList)
	g.POST("", h.AdminCreate)
	g.PUT("/:id", h.AdminUpdate)
	g.DELETE("/:id", h.AdminDelete)
	g.POST("/upload-image", h.UploadImage)
}

func (h *Handler) AdminList(c *gin.Context) {
	banners, err := h.repo.ListAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if banners == nil {
		banners = []Banner{}
	}
	c.JSON(http.StatusOK, gin.H{"data": banners})
}

func (h *Handler) AdminCreate(c *gin.Context) {
	var req CreateBannerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	b := &Banner{
		Title:     req.Title,
		ImageURL:  req.ImageURL,
		LinkURL:   req.LinkURL,
		Position:  req.Position,
		Remark:    req.Remark,
		SortOrder: req.SortOrder,
		Enabled:   true,
	}
	if req.Position == "" {
		b.Position = "electricity"
	}
	if req.Enabled != nil {
		b.Enabled = *req.Enabled
	}

	if err := h.repo.Create(b); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": b})
}

func (h *Handler) AdminUpdate(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效 ID"})
		return
	}

	existing, err := h.repo.GetByID(id)
	if err != nil || existing == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Banner 不存在"})
		return
	}

	var req UpdateBannerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Title != nil {
		existing.Title = *req.Title
	}
	if req.ImageURL != nil {
		existing.ImageURL = *req.ImageURL
	}
	if req.LinkURL != nil {
		existing.LinkURL = *req.LinkURL
	}
	if req.Position != nil {
		existing.Position = *req.Position
	}
	if req.Remark != nil {
		existing.Remark = *req.Remark
	}
	if req.SortOrder != nil {
		existing.SortOrder = *req.SortOrder
	}
	if req.Enabled != nil {
		existing.Enabled = *req.Enabled
	}

	if err := h.repo.Update(existing); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": existing})
}

func (h *Handler) AdminDelete(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效 ID"})
		return
	}

	if err := h.repo.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

var allowedExts = map[string]bool{
	".jpg": true, ".jpeg": true, ".png": true, ".gif": true,
	".webp": true, ".svg": true,
}

func (h *Handler) UploadImage(c *gin.Context) {
	file, header, err := c.Request.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请选择图片文件"})
		return
	}
	defer file.Close()

	ext := strings.ToLower(filepath.Ext(header.Filename))
	if !allowedExts[ext] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "仅支持 jpg/png/gif/webp/svg 格式"})
		return
	}

	if header.Size > 10*1024*1024 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "文件不能超过 10MB"})
		return
	}

	key := storage.GenerateKey("banners", ext)
	contentType := header.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "image/" + strings.TrimPrefix(ext, ".")
	}

	url, err := storage.Upload(c.Request.Context(), key, file, contentType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "上传失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"url": url})
}
