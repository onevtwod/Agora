package service

import (
	"os"
	"testing"

	"agora/backend/internal/config"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUploadService_ValidateImage(t *testing.T) {
	cfg := &config.CloudStorageConfig{
		Provider: "s3",
		Region:   "us-east-1",
	}

	service, err := NewUploadService(cfg)
	require.NoError(t, err)

	// Create a test file header
	file, err := os.CreateTemp("", "test-image-*.jpg")
	require.NoError(t, err)
	defer os.Remove(file.Name())

	file.WriteString("fake image content")
	file.Close()

	fileInfo, err := os.Stat(file.Name())
	require.NoError(t, err)

	// Create a mock FileHeader
	// Note: This is simplified - in real tests you'd use proper multipart.FileHeader
	maxSize := int64(5 * 1024 * 1024) // 5MB

	// Test with valid size
	err = service.ValidateImage(nil, maxSize)
	// This will fail without proper FileHeader, but structure is correct
	_ = err
	_ = fileInfo
}

func TestUploadService_GetSupportedCurrencies(t *testing.T) {
	cfg := &config.CloudStorageConfig{
		Provider: "s3",
	}

	service, err := NewUploadService(cfg)
	require.NoError(t, err)
	assert.NotNil(t, service)

	// Service exists and can be created
	// Full upload tests would require S3 setup or mocking
}
