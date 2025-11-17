package service

import (
	"context"
	"fmt"

	"agora/backend/internal/config"
	"agora/backend/internal/repository"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/messaging"
	"google.golang.org/api/option"
)

// PushNotificationService handles push notifications via FCM
type PushNotificationService struct {
	app        *firebase.App
	client     *messaging.Client
	deviceRepo *repository.DeviceTokenRepository
}

// NewPushNotificationService creates a new push notification service
func NewPushNotificationService(cfg *config.FCMConfig, deviceRepo *repository.DeviceTokenRepository) (*PushNotificationService, error) {
	if cfg.ServerKey == "" || cfg.ProjectID == "" {
		return nil, fmt.Errorf("FCM configuration is required")
	}

	// Initialize Firebase app
	opt := option.WithAPIKey(cfg.ServerKey)
	app, err := firebase.NewApp(context.Background(), &firebase.Config{
		ProjectID: cfg.ProjectID,
	}, opt)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize Firebase app: %w", err)
	}

	// Get messaging client
	client, err := app.Messaging(context.Background())
	if err != nil {
		return nil, fmt.Errorf("failed to get messaging client: %w", err)
	}

	return &PushNotificationService{
		app:        app,
		client:     client,
		deviceRepo: deviceRepo,
	}, nil
}

// Send sends a push notification to a user
func (s *PushNotificationService) Send(ctx context.Context, userID string, title, body string, data map[string]string) error {
	// Get all device tokens for the user
	tokens, err := s.deviceRepo.GetByUserID(userID)
	if err != nil {
		return fmt.Errorf("failed to get device tokens: %w", err)
	}

	if len(tokens) == 0 {
		return nil // No devices to send to
	}

	// Prepare device tokens
	deviceTokens := make([]string, 0, len(tokens))
	for _, token := range tokens {
		deviceTokens = append(deviceTokens, token.Token)
	}

	// Create message
	message := &messaging.MulticastMessage{
		Notification: &messaging.Notification{
			Title: title,
			Body:  body,
		},
		Data:   data,
		Tokens: deviceTokens,
	}

	// Send message
	response, err := s.client.SendMulticast(ctx, message)
	if err != nil {
		return fmt.Errorf("failed to send push notification: %w", err)
	}

	// Handle invalid tokens
	if response.FailureCount > 0 {
		for i, resp := range response.Responses {
			if !resp.Success {
				// Remove invalid token
				if resp.Error != nil {
					// Token is invalid, remove it
					_ = s.deviceRepo.DeleteByToken(deviceTokens[i])
				}
			}
		}
	}

	return nil
}

// SendToToken sends a push notification to a specific device token
func (s *PushNotificationService) SendToToken(ctx context.Context, token string, title, body string, data map[string]string) error {
	message := &messaging.Message{
		Notification: &messaging.Notification{
			Title: title,
			Body:  body,
		},
		Data: map[string]string(data),
		Token: token,
	}

	_, err := s.client.Send(ctx, message)
	if err != nil {
		// If token is invalid, try to remove it
		if messaging.IsInvalidArgument(err) || messaging.IsRegistrationTokenNotRegistered(err) {
			_ = s.deviceRepo.DeleteByToken(token)
		}
		return fmt.Errorf("failed to send push notification: %w", err)
	}

	return nil
}

