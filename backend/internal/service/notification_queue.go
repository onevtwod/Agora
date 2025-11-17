package service

import (
	"agora/backend/internal/models"
	"time"
)

// NotificationJobType represents the type of notification job
type NotificationJobType string

const (
	JobTypeSendPush   NotificationJobType = "send_push"
	JobTypeSendEmail  NotificationJobType = "send_email"
	JobTypeSendSMS    NotificationJobType = "send_sms"
	JobTypeSendInApp  NotificationJobType = "send_in_app"
)

// NotificationJob represents a job in the queue
type NotificationJob struct {
	Type      NotificationJobType
	UserID    string
	NotificationID string
	Channel   models.NotificationChannel
	Title     string
	Message   string
	Data      models.NotificationData
	RetryCount int
	CreatedAt time.Time
}

// NotificationQueueService handles the notification job queue
type NotificationQueueService struct {
	pushQueue   chan *NotificationJob
	emailQueue  chan *NotificationJob
	smsQueue    chan *NotificationJob
	inAppQueue  chan *NotificationJob
	maxRetries  int
}

// NewNotificationQueueService creates a new notification queue service
func NewNotificationQueueService(queueSize int, maxRetries int) *NotificationQueueService {
	return &NotificationQueueService{
		pushQueue:  make(chan *NotificationJob, queueSize),
		emailQueue: make(chan *NotificationJob, queueSize),
		smsQueue:   make(chan *NotificationJob, queueSize),
		inAppQueue: make(chan *NotificationJob, queueSize),
		maxRetries: maxRetries,
	}
}

// Enqueue adds a job to the appropriate queue
func (q *NotificationQueueService) Enqueue(job *NotificationJob) error {
	job.CreatedAt = time.Now()
	
	switch job.Type {
	case JobTypeSendPush:
		select {
		case q.pushQueue <- job:
			return nil
		default:
			return ErrQueueFull
		}
	case JobTypeSendEmail:
		select {
		case q.emailQueue <- job:
			return nil
		default:
			return ErrQueueFull
		}
	case JobTypeSendSMS:
		select {
		case q.smsQueue <- job:
			return nil
		default:
			return ErrQueueFull
		}
	case JobTypeSendInApp:
		select {
		case q.inAppQueue <- job:
			return nil
		default:
			return ErrQueueFull
		}
	default:
		return ErrInvalidJobType
	}
}

// DequeuePush removes a push job from the queue
func (q *NotificationQueueService) DequeuePush() *NotificationJob {
	select {
	case job := <-q.pushQueue:
		return job
	case <-time.After(100 * time.Millisecond):
		return nil
	}
}

// DequeueEmail removes an email job from the queue
func (q *NotificationQueueService) DequeueEmail() *NotificationJob {
	select {
	case job := <-q.emailQueue:
		return job
	case <-time.After(100 * time.Millisecond):
		return nil
	}
}

// DequeueSMS removes an SMS job from the queue
func (q *NotificationQueueService) DequeueSMS() *NotificationJob {
	select {
	case job := <-q.smsQueue:
		return job
	case <-time.After(100 * time.Millisecond):
		return nil
	}
}

// DequeueInApp removes an in-app job from the queue
func (q *NotificationQueueService) DequeueInApp() *NotificationJob {
	select {
	case job := <-q.inAppQueue:
		return job
	case <-time.After(100 * time.Millisecond):
		return nil
	}
}

// ShouldRetry checks if a job should be retried
func (q *NotificationQueueService) ShouldRetry(job *NotificationJob) bool {
	return job.RetryCount < q.maxRetries
}

// IncrementRetry increments the retry count for a job
func (q *NotificationQueueService) IncrementRetry(job *NotificationJob) {
	job.RetryCount++
}

// Errors
var (
	ErrQueueFull      = &QueueError{Message: "queue is full"}
	ErrInvalidJobType = &QueueError{Message: "invalid job type"}
)

// QueueError represents a queue error
type QueueError struct {
	Message string
}

func (e *QueueError) Error() string {
	return e.Message
}

