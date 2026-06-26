package scheduler

import (
	"context"

	"cloud-platform/backend/internal/shared/db"
)

// Repository handles job data access
type Repository struct{}

// NewRepository creates a new job repository
func NewRepository() *Repository {
	return &Repository{}
}

// Create creates a new job
func (r *Repository) Create(ctx context.Context, job *Job) error {
	_, err := db.Engine().Insert(job)
	return err
}

// FindByID finds a job by ID
func (r *Repository) FindByID(ctx context.Context, id int64) (*Job, error) {
	job := &Job{}
	has, err := db.Engine().ID(id).Get(job)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil
	}
	return job, nil
}

// Update updates a job
func (r *Repository) Update(ctx context.Context, job *Job) error {
	_, err := db.Engine().ID(job.ID).Update(job)
	return err
}

// Delete deletes a job
func (r *Repository) Delete(ctx context.Context, id int64) error {
	_, err := db.Engine().ID(id).Delete(&Job{})
	return err
}

// ListByUser lists jobs by user
func (r *Repository) ListByUser(ctx context.Context, userID int64, query ListJobsQuery) ([]*Job, int64, error) {
	jobs := make([]*Job, 0)
	session := db.Engine().Where("user_id = ?", userID)

	if query.Status != "" {
		session = session.Where("status = ?", query.Status)
	}

	total, err := session.
		Desc("created_at").
		Limit(query.PageSize, (query.Page-1)*query.PageSize).
		FindAndCount(&jobs)
	if err != nil {
		return nil, 0, err
	}

	return jobs, total, nil
}

// ListPending lists pending jobs
func (r *Repository) ListPending(ctx context.Context) ([]*Job, error) {
	jobs := make([]*Job, 0)
	err := db.Engine().
		Where("status = ?", JobStatusPending).
		Asc("priority", "created_at").
		Find(&jobs)
	return jobs, err
}

// GetLogs gets job logs
func (r *Repository) GetLogs(ctx context.Context, jobID int64) ([]*JobLog, error) {
	logs := make([]*JobLog, 0)
	err := db.Engine().
		Where("job_id = ?", jobID).
		Asc("created_at").
		Find(&logs)
	return logs, err
}

// AddLog adds a job log
func (r *Repository) AddLog(ctx context.Context, log *JobLog) error {
	_, err := db.Engine().Insert(log)
	return err
}

// ListAll 管理端：列出所有用户的任务（支持过滤）
func (r *Repository) ListAll(ctx context.Context, query AdminListJobsQuery) ([]*Job, int64, error) {
	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PageSize <= 0 {
		query.PageSize = 20
	}

	jobs := make([]*Job, 0)
	session := db.Engine().NewSession()
	defer session.Close()

	if query.Status != "" {
		session = session.Where("status = ?", query.Status)
	}
	if query.UserID > 0 {
		session = session.Where("user_id = ?", query.UserID)
	}

	total, err := session.
		Desc("created_at").
		Limit(query.PageSize, (query.Page-1)*query.PageSize).
		FindAndCount(&jobs)
	if err != nil {
		return nil, 0, err
	}

	return jobs, total, nil
}
