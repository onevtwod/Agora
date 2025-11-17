package worker

import (
	"context"
	"sync"
	"time"

	"agora/backend/internal/service"

	"go.uber.org/zap"
)

// NotificationWorkerPool manages a pool of workers to process notification jobs
type NotificationWorkerPool struct {
	notificationService *service.NotificationService
	queue                *service.NotificationQueueService
	workerCount          int
	wg                   sync.WaitGroup
	ctx                  context.Context
	cancel               context.CancelFunc
	logger               *zap.Logger
}

// NewNotificationWorkerPool creates a new notification worker pool
func NewNotificationWorkerPool(
	notificationService *service.NotificationService,
	queue *service.NotificationQueueService,
	workerCount int,
	logger *zap.Logger,
) *NotificationWorkerPool {
	ctx, cancel := context.WithCancel(context.Background())
	return &NotificationWorkerPool{
		notificationService: notificationService,
		queue:               queue,
		workerCount:         workerCount,
		ctx:                  ctx,
		cancel:               cancel,
		logger:               logger,
	}
}

// Start starts the worker pool
func (p *NotificationWorkerPool) Start() {
	p.logger.Info("Starting notification worker pool", zap.Int("workerCount", p.workerCount))

	// Start push workers
	for i := 0; i < p.workerCount; i++ {
		p.wg.Add(1)
		go p.worker("push", i, p.queue.DequeuePush)
	}

	// Start email workers
	for i := 0; i < p.workerCount; i++ {
		p.wg.Add(1)
		go p.worker("email", i, p.queue.DequeueEmail)
	}

	// Start SMS workers
	for i := 0; i < p.workerCount; i++ {
		p.wg.Add(1)
		go p.worker("sms", i, p.queue.DequeueSMS)
	}

	// Start in-app workers
	for i := 0; i < p.workerCount; i++ {
		p.wg.Add(1)
		go p.worker("inapp", i, p.queue.DequeueInApp)
	}
}

// Stop stops the worker pool
func (p *NotificationWorkerPool) Stop() {
	p.logger.Info("Stopping notification worker pool")
	p.cancel()
	p.wg.Wait()
	p.logger.Info("Notification worker pool stopped")
}

// worker processes jobs from a queue
func (p *NotificationWorkerPool) worker(name string, id int, dequeue func() *service.NotificationJob) {
	defer p.wg.Done()

	p.logger.Info("Worker started", zap.String("type", name), zap.Int("id", id))

	for {
		select {
		case <-p.ctx.Done():
			p.logger.Info("Worker stopping", zap.String("type", name), zap.Int("id", id))
			return

		default:
			job := dequeue()
			if job == nil {
				// No job available, wait a bit
				time.Sleep(100 * time.Millisecond)
				continue
			}

			p.logger.Debug("Processing job",
				zap.String("type", name),
				zap.Int("id", id),
				zap.String("jobType", string(job.Type)),
				zap.String("userID", job.UserID),
			)

			// Process job with timeout
			ctx, cancel := context.WithTimeout(p.ctx, 30*time.Second)
			err := p.notificationService.ProcessJob(ctx, job)
			cancel()

			if err != nil {
				p.logger.Error("Failed to process job",
					zap.String("type", name),
					zap.Int("id", id),
					zap.String("jobType", string(job.Type)),
					zap.String("userID", job.UserID),
					zap.Error(err),
					zap.Int("retryCount", job.RetryCount),
				)
			} else {
				p.logger.Debug("Job processed successfully",
					zap.String("type", name),
					zap.Int("id", id),
					zap.String("jobType", string(job.Type)),
					zap.String("userID", job.UserID),
				)
			}
		}
	}
}

