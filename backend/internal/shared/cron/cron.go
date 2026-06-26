package cron

import (
	"time"

	"cloud-platform/backend/internal/shared/logger"
	"go.uber.org/zap"
)

type Job struct {
	Name       string
	Schedule   time.Duration
	Fn         func() error
	RunOnStart bool
}

var jobs []Job
var stopCh chan struct{}

// Register adds a cron job that runs every schedule interval (first run after the interval elapses).
func Register(name string, schedule time.Duration, fn func() error) {
	jobs = append(jobs, Job{Name: name, Schedule: schedule, Fn: fn})
}

// RegisterImmediate adds a cron job that runs once at startup and then every schedule interval.
// Use for daily-or-longer jobs where a missed run on restart would lose a day's work.
func RegisterImmediate(name string, schedule time.Duration, fn func() error) {
	jobs = append(jobs, Job{Name: name, Schedule: schedule, Fn: fn, RunOnStart: true})
}

// Start launches all registered cron jobs
func Start() {
	stopCh = make(chan struct{})

	for _, job := range jobs {
		go runJob(job)
	}

	logger.Info("cron scheduler started", zap.Int("jobs", len(jobs)))
}

func runJob(job Job) {
	if job.RunOnStart {
		executeJob(job)
	}

	ticker := time.NewTicker(job.Schedule)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			executeJob(job)
		case <-stopCh:
			return
		}
	}
}

func executeJob(job Job) {
	defer func() {
		if r := recover(); r != nil {
			logger.Error("cron job panicked",
				zap.String("job", job.Name),
				zap.Any("recover", r),
			)
		}
	}()

	logger.Info("cron job executing", zap.String("job", job.Name))
	if err := job.Fn(); err != nil {
		logger.Error("cron job failed",
			zap.String("job", job.Name),
			zap.Error(err),
		)
	}
}

// Stop halts all cron jobs
func Stop() {
	if stopCh != nil {
		close(stopCh)
	}
}
