package service

// ExchangeServiceInterface defines the interface for exchange rate services
type ExchangeServiceInterface interface {
	GetExchangeRates() (map[string]float64, error)
	ConvertToCrypto(usdAmount float64) (map[string]float64, error)
	GetCryptoPrice(currency string) (float64, error)
}

// PaymentServiceInterface defines the interface for payment services
type PaymentServiceInterface interface {
	GeneratePaymentAddress(currency string, amount float64, expiresInMinutes int) (*PaymentAddress, error)
	VerifyPayment(orderID, currency, transactionID string) (bool, int, error)
	GetPaymentStatus(orderID string) (string, error)
	GetRequiredConfirmations(currency string) int
	GetSupportedCurrencies() []string
}

// UploadServiceInterface defines the interface for upload services
type UploadServiceInterface interface {
	ValidateImage(fileHeader interface{}, maxSize int64) error
	UploadImage(fileHeader interface{}) (*UploadResult, error)
	UploadImages(fileHeaders []interface{}) ([]*UploadResult, error)
	DeleteImage(url string) error
}

