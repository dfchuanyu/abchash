package scheduler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// Handler handles job requests
type Handler struct {
	service *Service
}

// NewHandler creates a new job handler
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes registers job routes
func RegisterRoutes(r *gin.RouterGroup) {
	service := NewService()
	h := NewHandler(service)

	r.POST("", h.CreateJob)
	r.GET("", h.ListJobs)
	r.GET("/:id", h.GetJob)
	r.POST("/:id/cancel", h.CancelJob)
	r.GET("/:id/logs", h.GetJobLogs)
}

// CreateJobRequest represents a create job request
type CreateJobRequest struct {
	Name        string            `json:"name" binding:"required"`
	Description string            `json:"description"`
	Image       string            `json:"image" binding:"required"`
	Command     string            `json:"command"`
	GPUModel    string            `json:"gpu_model"`
	GPUCount    int               `json:"gpu_count"`
	CPUCores    int               `json:"cpu_cores"`
	Memory      int               `json:"memory"`
	Storage     int               `json:"storage"`
	EnvVars     map[string]string `json:"env_vars"`
	Priority    int               `json:"priority"`
}

// CreateJob creates a new job
func (h *Handler) CreateJob(c *gin.Context) {
	userID := c.GetInt64("user_id")

	var req CreateJobRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	job, err := h.service.Create(c.Request.Context(), userID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"job": job})
}

// ListJobsQuery represents list jobs query params
type ListJobsQuery struct {
	Page     int    `form:"page,default=1"`
	PageSize int    `form:"page_size,default=20"`
	Status   string `form:"status"`
}

// ListJobs lists user's jobs
func (h *Handler) ListJobs(c *gin.Context) {
	userID := c.GetInt64("user_id")

	var query ListJobsQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	jobs, total, err := h.service.ListByUser(c.Request.Context(), userID, query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"jobs":      jobs,
		"total":     total,
		"page":      query.Page,
		"page_size": query.PageSize,
	})
}

// GetJob gets a job by ID
func (h *Handler) GetJob(c *gin.Context) {
	userID := c.GetInt64("user_id")
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid job id"})
		return
	}

	job, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil || job == nil || job.UserID != userID {
		c.JSON(http.StatusNotFound, gin.H{"error": "job not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"job": job})
}

// CancelJob cancels a job
func (h *Handler) CancelJob(c *gin.Context) {
	userID := c.GetInt64("user_id")
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid job id"})
		return
	}

	if err := h.service.Cancel(c.Request.Context(), id, userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "job cancelled"})
}

// GetJobLogs gets job logs
func (h *Handler) GetJobLogs(c *gin.Context) {
	userID := c.GetInt64("user_id")
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid job id"})
		return
	}

	logs, err := h.service.GetLogs(c.Request.Context(), id, userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"logs": logs})
}

// ===== 后台管理 Handlers =====

// RegisterAdminRoutes 注册后台管理路由
func RegisterAdminRoutes(r *gin.RouterGroup) {
	service := NewService()
	h := NewHandler(service)

	r.GET("", h.AdminListJobs)          // GET    /admin/jobs — 查看所有用户的任务
	r.GET("/:id", h.AdminGetJob)        // GET    /admin/jobs/:id — 无需权限校验
	r.POST("/:id/cancel", h.AdminCancelJob) // POST /admin/jobs/:id/cancel — 管理员强制取消
}

// AdminListJobsQuery represents admin list jobs query params
type AdminListJobsQuery struct {
	Page     int    `form:"page,default=1"`
	PageSize int    `form:"page_size,default=20"`
	Status   string `form:"status"`
	UserID   int64  `form:"user_id"`
}

// AdminListJobs 管理端列表（查看所有用户的任务）
func (h *Handler) AdminListJobs(c *gin.Context) {
	var query AdminListJobsQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	jobs, total, err := h.service.AdminListAll(c.Request.Context(), query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"jobs":      jobs,
		"total":     total,
		"page":      query.Page,
		"page_size": query.PageSize,
	})
}

// AdminGetJob 管理端获取任务详情（无权限校验）
func (h *Handler) AdminGetJob(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid job id"})
		return
	}

	job, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil || job == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "job not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"job": job})
}

// AdminCancelJob 管理端取消任务（无需用户权限校验）
func (h *Handler) AdminCancelJob(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid job id"})
		return
	}

	if err := h.service.AdminCancel(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "任务已取消"})
}
