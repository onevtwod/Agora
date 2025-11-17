package testutil

import (
	"time"

	"agora/backend/internal/service"

	"github.com/stretchr/testify/mock"
)

// MockExchangeService is a mock implementation of ExchangeServiceInterface
type MockExchangeService struct {
	mock.Mock
}

// NewMockExchangeService creates a new mock exchange service with default behavior
func NewMockExchangeService() *MockExchangeService {
	mockSvc := &MockExchangeService{}
	// Set default return values for common methods
	rates := map[string]float64{
		"BTC":  50000.0,
		"ETH":  3000.0,
		"USDT": 1.0,
	}
	mockSvc.On("GetExchangeRates").Return(rates, nil)
	mockSvc.On("GetCryptoPrice", "BTC").Return(50000.0, nil)
	mockSvc.On("GetCryptoPrice", "ETH").Return(3000.0, nil)
	mockSvc.On("GetCryptoPrice", "USDT").Return(1.0, nil)
	mockSvc.On("ConvertToCrypto", mock.AnythingOfType("float64")).Return(rates, nil)
	return mockSvc
}

func (m *MockExchangeService) GetExchangeRates() (map[string]float64, error) {
	args := m.Called()
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]float64), args.Error(1)
}

func (m *MockExchangeService) GetCryptoPrice(currency string) (float64, error) {
	args := m.Called(currency)
	return args.Get(0).(float64), args.Error(1)
}

func (m *MockExchangeService) ConvertToCrypto(usdAmount float64) (map[string]float64, error) {
	args := m.Called(usdAmount)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]float64), args.Error(1)
}

// MockPaymentService is a mock implementation of PaymentServiceInterface
type MockPaymentService struct {
	mock.Mock
}

// NewMockPaymentService creates a new mock payment service
func NewMockPaymentService() *MockPaymentService {
	mockSvc := &MockPaymentService{}
	mockSvc.On("GeneratePaymentAddress", mock.Anything, mock.Anything, mock.Anything).
		Return(&service.PaymentAddress{
			Address:   "test-address",
			Amount:    100.0,
			Currency:  "BTC",
			QRCode:    "data:image/png;base64,test",
			ExpiresAt: time.Now().Add(60 * time.Minute),
		}, nil)
	mockSvc.On("VerifyPayment", mock.Anything, mock.Anything, mock.Anything).
		Return(true, 1, nil)
	mockSvc.On("GetPaymentStatus", mock.Anything).
		Return("pending", nil)
	mockSvc.On("GetRequiredConfirmations", mock.Anything).
		Return(1)
	mockSvc.On("GetSupportedCurrencies").
		Return([]string{"BTC", "ETH", "USDT"})
	return mockSvc
}

func (m *MockPaymentService) GeneratePaymentAddress(currency string, amount float64, expiresInMinutes int) (*service.PaymentAddress, error) {
	args := m.Called(currency, amount, expiresInMinutes)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*service.PaymentAddress), args.Error(1)
}

func (m *MockPaymentService) VerifyPayment(orderID, currency, transactionID string) (bool, int, error) {
	args := m.Called(orderID, currency, transactionID)
	return args.Bool(0), args.Get(1).(int), args.Error(2)
}

func (m *MockPaymentService) GetPaymentStatus(orderID string) (string, error) {
	args := m.Called(orderID)
	return args.String(0), args.Error(1)
}

func (m *MockPaymentService) GetRequiredConfirmations(currency string) int {
	args := m.Called(currency)
	return args.Int(0)
}

func (m *MockPaymentService) GetSupportedCurrencies() []string {
	args := m.Called()
	if args.Get(0) == nil {
		return nil
	}
	return args.Get(0).([]string)
}

// MockUploadService is a mock implementation of UploadServiceInterface
type MockUploadService struct {
	mock.Mock
}

// NewMockUploadService creates a new mock upload service
func NewMockUploadService() *MockUploadService {
	mockSvc := &MockUploadService{}
	mockSvc.On("UploadImage", mock.Anything).
		Return(&service.UploadResult{
			URL:      "https://example.com/image.jpg",
			Filename: "test.jpg",
			Size:     1024,
		}, nil)
	mockSvc.On("UploadImages", mock.Anything).
		Return([]*service.UploadResult{
			{URL: "https://example.com/image1.jpg", Filename: "test1.jpg", Size: 1024},
		}, nil)
	mockSvc.On("DeleteImage", mock.Anything).
		Return(nil)
	return mockSvc
}

func (m *MockUploadService) ValidateImage(fileHeader interface{}, maxSize int64) error {
	args := m.Called(fileHeader, maxSize)
	return args.Error(0)
}

func (m *MockUploadService) UploadImage(fileHeader interface{}) (*service.UploadResult, error) {
	args := m.Called(fileHeader)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*service.UploadResult), args.Error(1)
}

func (m *MockUploadService) UploadImages(fileHeaders []interface{}) ([]*service.UploadResult, error) {
	args := m.Called(fileHeaders)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*service.UploadResult), args.Error(1)
}

func (m *MockUploadService) DeleteImage(url string) error {
	args := m.Called(url)
	return args.Error(0)
}
