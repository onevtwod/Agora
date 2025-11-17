package service

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"path/filepath"
	"strings"
	"time"

	"agora/backend/internal/config"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3"
)

// UploadService handles file uploads to cloud storage
type UploadService struct {
	config   *config.CloudStorageConfig
	s3Client *s3.S3
}

// UploadResult represents the result of an upload
type UploadResult struct {
	URL      string `json:"url"`
	Filename string `json:"filename"`
	Size     int64  `json:"size"`
}

// NewUploadService creates a new upload service
func NewUploadService(cfg *config.CloudStorageConfig) (*UploadService, error) {
	service := &UploadService{
		config: cfg,
	}

	if cfg.Provider == "s3" {
		awsConfig := &aws.Config{
			Region: aws.String(cfg.Region),
			Credentials: credentials.NewStaticCredentials(
				cfg.AccessKey,
				cfg.SecretKey,
				"",
			),
		}

		if cfg.Endpoint != "" {
			awsConfig.Endpoint = aws.String(cfg.Endpoint)
			awsConfig.S3ForcePathStyle = aws.Bool(true)
		}

		sess, err := session.NewSession(awsConfig)
		if err != nil {
			return nil, fmt.Errorf("failed to create AWS session: %w", err)
		}

		service.s3Client = s3.New(sess)
	}

	return service, nil
}

// ValidateImage validates an image file
func (s *UploadService) ValidateImage(fileHeader *multipart.FileHeader, maxSize int64) error {
	// Check file size
	if fileHeader.Size > maxSize {
		return fmt.Errorf("file size exceeds maximum allowed size of %d bytes", maxSize)
	}

	// Check file extension
	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	allowedExts := []string{".jpg", ".jpeg", ".png", ".gif", ".webp"}
	allowed := false
	for _, allowedExt := range allowedExts {
		if ext == allowedExt {
			allowed = true
			break
		}
	}

	if !allowed {
		return fmt.Errorf("file type not allowed. Allowed types: %v", allowedExts)
	}

	return nil
}

// UploadImage uploads a single image file
func (s *UploadService) UploadImage(fileHeader *multipart.FileHeader) (*UploadResult, error) {
	if s.config.Provider == "s3" {
		return s.uploadToS3(fileHeader)
	}

	return nil, fmt.Errorf("unsupported storage provider: %s", s.config.Provider)
}

// UploadImages uploads multiple image files
func (s *UploadService) UploadImages(fileHeaders []*multipart.FileHeader) ([]*UploadResult, error) {
	results := make([]*UploadResult, 0, len(fileHeaders))

	for _, fileHeader := range fileHeaders {
		result, err := s.UploadImage(fileHeader)
		if err != nil {
			return nil, err
		}
		results = append(results, result)
	}

	return results, nil
}

// DeleteImage deletes an image from storage
func (s *UploadService) DeleteImage(url string) error {
	if s.config.Provider == "s3" {
		return s.deleteFromS3(url)
	}

	return fmt.Errorf("unsupported storage provider: %s", s.config.Provider)
}

// uploadToS3 uploads a file to S3
func (s *UploadService) uploadToS3(fileHeader *multipart.FileHeader) (*UploadResult, error) {
	file, err := fileHeader.Open()
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	// Generate unique filename
	filename := fmt.Sprintf("%d_%s", time.Now().UnixNano(), fileHeader.Filename)
	key := fmt.Sprintf("images/%s", filename)

	// Read file content
	buf := bytes.NewBuffer(nil)
	if _, err := io.Copy(buf, file); err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	// Determine content type
	contentType := "image/jpeg"
	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	switch ext {
	case ".png":
		contentType = "image/png"
	case ".gif":
		contentType = "image/gif"
	case ".webp":
		contentType = "image/webp"
	}

	// Upload to S3
	_, err = s.s3Client.PutObject(&s3.PutObjectInput{
		Bucket:      aws.String(s.config.Bucket),
		Key:         aws.String(key),
		Body:        bytes.NewReader(buf.Bytes()),
		ContentType: aws.String(contentType),
		ACL:         aws.String("public-read"),
	})

	if err != nil {
		return nil, fmt.Errorf("failed to upload to S3: %w", err)
	}

	// Generate URL
	url := fmt.Sprintf("%s/%s", s.config.BaseURL, key)
	if s.config.BaseURL == "" {
		url = fmt.Sprintf("https://%s.s3.%s.amazonaws.com/%s", s.config.Bucket, s.config.Region, key)
	}

	return &UploadResult{
		URL:      url,
		Filename: filename,
		Size:     fileHeader.Size,
	}, nil
}

// deleteFromS3 deletes a file from S3
func (s *UploadService) deleteFromS3(url string) error {
	// Extract key from URL
	key := strings.TrimPrefix(url, s.config.BaseURL+"/")
	if s.config.BaseURL == "" {
		// Extract from S3 URL format
		parts := strings.Split(url, "/")
		if len(parts) < 4 {
			return fmt.Errorf("invalid S3 URL format")
		}
		key = strings.Join(parts[3:], "/")
	}

	_, err := s.s3Client.DeleteObject(&s3.DeleteObjectInput{
		Bucket: aws.String(s.config.Bucket),
		Key:    aws.String(key),
	})

	return err
}
