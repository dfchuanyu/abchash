package taskqueue

import (
	"fmt"
	"time"

	"cloud-platform/backend/internal/shared/logger"
	"go.uber.org/zap"
)

// TaskFunc is the signature of a task handler
type TaskFunc func(payload interface{}) error

const maxRetries = 3

var taskChan chan taskItem
var queueCapacity int

type taskItem struct {
	name    string
	handler TaskFunc
	payload interface{}
	attempt int
}

// Init starts the background worker pool
func Init(workerCount int) {
	if workerCount <= 0 {
		workerCount = 4
	}
	queueCapacity = 1000
	taskChan = make(chan taskItem, queueCapacity)

	for i := 0; i < workerCount; i++ {
		go worker(i)
	}

	logger.Info("task queue started", zap.Int("workers", workerCount))
}

func worker(id int) {
	for task := range taskChan {
		func() {
			defer func() {
				if r := recover(); r != nil {
					logger.Error("task panicked",
						zap.String("task", task.name),
						zap.Int("attempt", task.attempt),
						zap.Any("recover", r),
					)
				}
			}()

			if err := task.handler(task.payload); err != nil {
				logger.Error("task failed",
					zap.String("task", task.name),
					zap.Int("attempt", task.attempt),
					zap.Error(err),
				)
				if task.attempt < maxRetries {
					delay := time.Duration(1<<uint(task.attempt)) * time.Second
					go func(t taskItem) {
						time.Sleep(delay)
						t.attempt++
						select {
						case taskChan <- t:
							logger.Info("task requeued for retry",
								zap.String("task", t.name),
								zap.Int("attempt", t.attempt),
							)
						default:
							logger.Error("task retry failed: queue full",
								zap.String("task", t.name),
								zap.Int("attempt", t.attempt),
							)
						}
					}(task)
				} else {
					logger.Error("task exhausted all retries",
						zap.String("task", task.name),
						zap.Int("max_retries", maxRetries),
					)
				}
			} else {
				logger.Info("task completed", zap.String("task", task.name))
			}
		}()
	}
}

// Enqueue submits a task for async execution.
// Returns an error if the queue is full so callers can handle back-pressure.
func Enqueue(name string, handler TaskFunc, payload interface{}) error {
	if taskChan == nil {
		logger.Error("task queue not initialized, running synchronously", zap.String("task", name))
		if err := handler(payload); err != nil {
			logger.Error("sync task failed", zap.String("task", name), zap.Error(err))
			return err
		}
		return nil
	}

	pending := len(taskChan)
	if pending > queueCapacity*80/100 {
		logger.Warn("task queue high watermark",
			zap.Int("pending", pending),
			zap.Int("capacity", queueCapacity),
		)
	}

	select {
	case taskChan <- taskItem{name: name, handler: handler, payload: payload, attempt: 1}:
		return nil
	default:
		logger.Error("task queue full, dropping task",
			zap.String("task", name),
			zap.Int("capacity", queueCapacity),
		)
		return fmt.Errorf("task queue full, cannot enqueue %s", name)
	}
}
