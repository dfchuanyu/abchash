package scheduler

import (
	"context"
	"encoding/json"
	"errors"
)

// Service handles job business logic
type Service struct {
	repo *Repository
}

// NewService creates a new job service
func NewService() *Service {
	return &Service{
		repo: NewRepository(),
	}
}

// Create creates a new job
func (s *Service) Create(ctx context.Context, userID int64, req CreateJobRequest) (*Job, error) {
	envVarsJSON := ""
	if req.EnvVars != nil {
		data, _ := json.Marshal(req.EnvVars)
		envVarsJSON = string(data)
	}

	// Set defaults
	if req.GPUCount == 0 {
		req.GPUCount = 1
	}
	if req.CPUCores == 0 {
		req.CPUCores = 4
	}
	if req.Memory == 0 {
		req.Memory = 8
	}
	if req.Storage == 0 {
		req.Storage = 50
	}

	job := &Job{
		UserID:      userID,
		Name:        req.Name,
		Description: req.Description,
		Image:       req.Image,
		Command:     req.Command,
		GPUModel:    req.GPUModel,
		GPUCount:    req.GPUCount,
		CPUCores:    req.CPUCores,
		Memory:      req.Memory,
		Storage:     req.Storage,
		EnvVars:     envVarsJSON,
		Status:      string(JobStatusPending),
		Priority:    req.Priority,
	}

	if err := s.repo.Create(ctx, job); err != nil {
		return nil, err
	}

	// TODO: Trigger job scheduling
	// events.Publish(ctx, events.NewEvent(events.EventJobCreated, map[string]interface{}{"job_id": job.ID}))

	return job, nil
}

// GetByID gets a job by ID
func (s *Service) GetByID(ctx context.Context, id int64) (*Job, error) {
	return s.repo.FindByID(ctx, id)
}

// ListByUser lists jobs by user
func (s *Service) ListByUser(ctx context.Context, userID int64, query ListJobsQuery) ([]*Job, int64, error) {
	return s.repo.ListByUser(ctx, userID, query)
}

// Cancel cancels a job
func (s *Service) Cancel(ctx context.Context, jobID, userID int64) error {
	job, err := s.repo.FindByID(ctx, jobID)
	if err != nil || job == nil {
		return errors.New("job not found")
	}

	if job.UserID != userID {
		return errors.New("unauthorized")
	}

	if job.Status == string(JobStatusCompleted) || job.Status == string(JobStatusFailed) || job.Status == string(JobStatusCancelled) {
		return errors.New("job already finished")
	}

	job.Status = string(JobStatusCancelled)
	return s.repo.Update(ctx, job)
}

// GetLogs gets job logs
func (s *Service) GetLogs(ctx context.Context, jobID, userID int64) ([]*JobLog, error) {
	job, err := s.repo.FindByID(ctx, jobID)
	if err != nil || job == nil {
		return nil, errors.New("job not found")
	}

	if job.UserID != userID {
		return nil, errors.New("unauthorized")
	}

	return s.repo.GetLogs(ctx, jobID)
}

// UpdateStatus updates job status
func (s *Service) UpdateStatus(ctx context.Context, jobID int64, status JobStatus) error {
	job, err := s.repo.FindByID(ctx, jobID)
	if err != nil || job == nil {
		return errors.New("job not found")
	}

	job.Status = string(status)
	return s.repo.Update(ctx, job)
}

// ===== 管理端专用方法 =====

// AdminListAll 管理端列出所有用户的任务（无 userID 限制）
func (s *Service) AdminListAll(ctx context.Context, query AdminListJobsQuery) ([]*Job, int64, error) {
	return s.repo.ListAll(ctx, query)
}

// AdminCancel 管理端取消任务（无用户权限校验）
func (s *Service) AdminCancel(ctx context.Context, jobID int64) error {
	job, err := s.repo.FindByID(ctx, jobID)
	if err != nil || job == nil {
		return errors.New("任务不存在")
	}

	if job.Status == string(JobStatusCompleted) || job.Status == string(JobStatusFailed) || job.Status == string(JobStatusCancelled) {
		return errors.New("任务已结束，无法取消")
	}

	job.Status = string(JobStatusCancelled)
	return s.repo.Update(ctx, job)
}
