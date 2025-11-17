package service

import (
	"context"
	"fmt"

	"agora/backend/internal/config"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/sns"
	snsTypes "github.com/aws/aws-sdk-go-v2/service/sns/types"
)

// SMSService handles SMS notifications via AWS SNS
type SMSService struct {
	client          *sns.Client
	defaultSenderID string
}

// NewSMSService creates a new SMS service
func NewSMSService(cfg *config.SNSConfig) (*SMSService, error) {
	if cfg.Region == "" || cfg.AccessKey == "" || cfg.SecretKey == "" {
		return nil, fmt.Errorf("SNS configuration is required")
	}

	// Create AWS config
	awsCfg, err := awsconfig.LoadDefaultConfig(context.Background(),
		awsconfig.WithRegion(cfg.Region),
		awsconfig.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
			cfg.AccessKey,
			cfg.SecretKey,
			"",
		)),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to load AWS config: %w", err)
	}

	client := sns.NewFromConfig(awsCfg)

	return &SMSService{
		client:          client,
		defaultSenderID: cfg.DefaultSenderID,
	}, nil
}

// Send sends an SMS message
func (s *SMSService) Send(ctx context.Context, phoneNumber, message string) error {
	input := &sns.PublishInput{
		PhoneNumber: aws.String(phoneNumber),
		Message:     aws.String(message),
	}

	if s.defaultSenderID != "" {
		input.MessageAttributes = map[string]snsTypes.MessageAttributeValue{
			"AWS.SNS.SMS.SenderID": snsTypes.MessageAttributeValue{
				DataType:    aws.String("String"),
				StringValue: aws.String(s.defaultSenderID),
			},
		}
	}

	_, err := s.client.Publish(ctx, input)
	if err != nil {
		return fmt.Errorf("failed to send SMS: %w", err)
	}

	return nil
}
