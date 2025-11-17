package service

import (
	"context"
	"fmt"
	"time"

	"agora/backend/internal/models"
	"agora/backend/internal/repository"
	"agora/backend/internal/logger"

	"go.uber.org/zap"
)

// NotificationService orchestrates notification delivery across all channels
type NotificationService struct {
	notifRepo      *repository.NotificationRepository
	prefRepo       *repository.NotificationPreferenceRepository
	pushService    *PushNotificationService
	emailService   *EmailService
	smsService     *SMSService
	wsService      *WebSocketService
	queue          *NotificationQueueService
	logger         *zap.Logger
}

// NewNotificationService creates a new notification service
func NewNotificationService(
	notifRepo *repository.NotificationRepository,
	prefRepo *repository.NotificationPreferenceRepository,
	pushService *PushNotificationService,
	emailService *EmailService,
	smsService *SMSService,
	wsService *WebSocketService,
	queue *NotificationQueueService,
) *NotificationService {
	return &NotificationService{
		notifRepo:    notifRepo,
		prefRepo:     prefRepo,
		pushService:  pushService,
		emailService: emailService,
		smsService:   smsService,
		wsService:    wsService,
		queue:        queue,
		logger:       logger.Logger,
	}
}

// SendRequest represents a notification send request
type SendRequest struct {
	UserID    string
	Type      models.NotificationType
	Title     string
	Message   string
	Data      models.NotificationData
	Channels  []models.NotificationChannel // If empty, uses all enabled channels
	Async     bool                          // If true, queues for async processing
}

// Send sends a notification to a user via enabled channels
func (s *NotificationService) Send(ctx context.Context, req *SendRequest) error {
	// Determine which channels to use
	channels := req.Channels
	if len(channels) == 0 {
		// Get all enabled channels for this event type
		channels = s.getEnabledChannels(req.UserID, req.Type)
	}

	if len(channels) == 0 {
		s.logger.Info("No enabled channels for notification",
			zap.String("userID", req.UserID),
			zap.String("type", string(req.Type)),
		)
		return nil
	}

	// Create notification records and queue jobs
	for _, channel := range channels {
		// Check if this specific channel is enabled for this event
		enabled, err := s.prefRepo.IsEnabled(req.UserID, channel, req.Type)
		if err != nil {
			s.logger.Warn("Failed to check preference", zap.Error(err))
			continue
		}
		if !enabled {
			continue
		}

		// Create notification record
		notification := &models.Notification{
			UserID:  req.UserID,
			Type:    req.Type,
			Channel: channel,
			Title:   req.Title,
			Message: req.Message,
			Data:    req.Data,
			Read:    false,
		}

		if err := s.notifRepo.Create(notification); err != nil {
			s.logger.Error("Failed to create notification record", zap.Error(err))
			continue
		}

		// Queue or send immediately
		if req.Async {
			if err := s.queueNotification(notification); err != nil {
				s.logger.Error("Failed to queue notification", zap.Error(err))
			}
		} else {
			// Send immediately (for critical notifications)
			if err := s.sendNotification(ctx, notification); err != nil {
				s.logger.Error("Failed to send notification", zap.Error(err))
			} else {
				// Update sent_at timestamp
				_ = s.notifRepo.UpdateSentAt(notification.ID)
			}
		}
	}

	return nil
}

// getEnabledChannels returns all enabled channels for a user and event type
func (s *NotificationService) getEnabledChannels(userID string, eventType models.NotificationType) []models.NotificationChannel {
	channels := []models.NotificationChannel{
		models.NotificationChannelPush,
		models.NotificationChannelEmail,
		models.NotificationChannelSMS,
		models.NotificationChannelInApp,
	}

	enabledChannels := make([]models.NotificationChannel, 0)
	for _, channel := range channels {
		enabled, err := s.prefRepo.IsEnabled(userID, channel, eventType)
		if err == nil && enabled {
			enabledChannels = append(enabledChannels, channel)
		}
	}

	return enabledChannels
}

// queueNotification queues a notification for async processing
func (s *NotificationService) queueNotification(notification *models.Notification) error {
	var jobType NotificationJobType
	switch notification.Channel {
	case models.NotificationChannelPush:
		jobType = JobTypeSendPush
	case models.NotificationChannelEmail:
		jobType = JobTypeSendEmail
	case models.NotificationChannelSMS:
		jobType = JobTypeSendSMS
	case models.NotificationChannelInApp:
		jobType = JobTypeSendInApp
	default:
		return fmt.Errorf("unknown channel: %s", notification.Channel)
	}

	job := &NotificationJob{
		Type:          jobType,
		UserID:        notification.UserID,
		NotificationID: notification.ID,
		Channel:       notification.Channel,
		Title:         notification.Title,
		Message:       notification.Message,
		Data:          notification.Data,
		RetryCount:    0,
		CreatedAt:     time.Now(),
	}

	return s.queue.Enqueue(job)
}

// sendNotification sends a notification immediately
func (s *NotificationService) sendNotification(ctx context.Context, notification *models.Notification) error {
	switch notification.Channel {
	case models.NotificationChannelPush:
		if s.pushService == nil {
			return fmt.Errorf("push notification service not initialized")
		}
		data := s.convertDataToMap(notification.Data)
		return s.pushService.Send(ctx, notification.UserID, notification.Title, notification.Message, data)

	case models.NotificationChannelEmail:
		if s.emailService == nil {
			return fmt.Errorf("email service not initialized")
		}
		// Get user email from repository
		userRepo := repository.NewUserRepository()
		user, err := userRepo.GetByID(notification.UserID)
		if err != nil {
			return fmt.Errorf("failed to get user: %w", err)
		}
		htmlBody := s.generateEmailHTML(notification)
		return s.emailService.SendHTML(ctx, user.Email, notification.Title, htmlBody)

	case models.NotificationChannelSMS:
		if s.smsService == nil {
			return fmt.Errorf("SMS service not initialized")
		}
		// Get user phone from data or user record
		phoneNumber := s.getPhoneNumber(notification)
		if phoneNumber == "" {
			return fmt.Errorf("phone number not available")
		}
		return s.smsService.Send(ctx, phoneNumber, notification.Message)

	case models.NotificationChannelInApp:
		if s.wsService == nil {
			return fmt.Errorf("WebSocket service not initialized")
		}
		return s.wsService.SendNotification(notification.UserID, notification)

	default:
		return fmt.Errorf("unknown channel: %s", notification.Channel)
	}
}

// convertDataToMap converts NotificationData to map[string]string for FCM
func (s *NotificationService) convertDataToMap(data models.NotificationData) map[string]string {
	result := make(map[string]string)
	for k, v := range data {
		result[k] = fmt.Sprintf("%v", v)
	}
	return result
}

// generateEmailHTML generates HTML email body
func (s *NotificationService) generateEmailHTML(notification *models.Notification) string {
	return fmt.Sprintf(`
		<!DOCTYPE html>
		<html>
		<head>
			<meta charset="UTF-8">
			<title>%s</title>
		</head>
		<body>
			<h2>%s</h2>
			<p>%s</p>
		</body>
		</html>
	`, notification.Title, notification.Title, notification.Message)
}

// getPhoneNumber extracts phone number from notification data or user
func (s *NotificationService) getPhoneNumber(notification *models.Notification) string {
	if notification.Data != nil {
		if phone, ok := notification.Data["phone"].(string); ok {
			return phone
		}
	}
	// Could also fetch from user record if phone is stored there
	return ""
}

// ProcessJob processes a queued notification job
func (s *NotificationService) ProcessJob(ctx context.Context, job *NotificationJob) error {
	// Get notification record
	notification, err := s.notifRepo.GetByID(job.NotificationID)
	if err != nil {
		return fmt.Errorf("failed to get notification: %w", err)
	}

	// Send notification
	if err := s.sendNotification(ctx, notification); err != nil {
		// Retry if possible
		if s.queue.ShouldRetry(job) {
			s.queue.IncrementRetry(job)
			return s.queue.Enqueue(job) // Re-queue for retry
		}
		return err
	}

	// Update sent_at timestamp
	return s.notifRepo.UpdateSentAt(notification.ID)
}

