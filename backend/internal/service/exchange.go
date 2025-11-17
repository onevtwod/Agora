package service

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"agora/backend/internal/config"
)

// ExchangeService handles cryptocurrency exchange rate fetching
type ExchangeService struct {
	config     *config.CoinGeckoConfig
	httpClient *http.Client
	cache      map[string]*RateCache
	cacheMutex sync.RWMutex
}

// RateCache holds cached exchange rate data
type RateCache struct {
	Rates     map[string]float64
	ExpiresAt time.Time
}

// NewExchangeService creates a new exchange service
func NewExchangeService(cfg *config.CoinGeckoConfig) *ExchangeService {
	return &ExchangeService{
		config: cfg,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		cache: make(map[string]*RateCache),
	}
}

// GetExchangeRates fetches exchange rates from CoinGecko
func (s *ExchangeService) GetExchangeRates() (map[string]float64, error) {
	// Check cache first
	s.cacheMutex.RLock()
	if cached, exists := s.cache["rates"]; exists && time.Now().Before(cached.ExpiresAt) {
		s.cacheMutex.RUnlock()
		return cached.Rates, nil
	}
	s.cacheMutex.RUnlock()

	// Fetch from API
	url := fmt.Sprintf("%s/simple/price?ids=bitcoin,ethereum,tether&vs_currencies=usd", s.config.APIURL)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	if s.config.APIKey != "" {
		req.Header.Set("x-cg-demo-api-key", s.config.APIKey)
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch rates: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	var data map[string]map[string]float64
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	// Convert to our format
	rates := make(map[string]float64)
	if btc, ok := data["bitcoin"]["usd"]; ok {
		rates["BTC"] = btc
	}
	if eth, ok := data["ethereum"]["usd"]; ok {
		rates["ETH"] = eth
	}
	if usdt, ok := data["tether"]["usd"]; ok {
		rates["USDT"] = usdt
	}

	// Cache for 5 minutes
	s.cacheMutex.Lock()
	s.cache["rates"] = &RateCache{
		Rates:     rates,
		ExpiresAt: time.Now().Add(5 * time.Minute),
	}
	s.cacheMutex.Unlock()

	return rates, nil
}

// ConvertToCrypto converts USD amount to cryptocurrency
func (s *ExchangeService) ConvertToCrypto(usdAmount float64) (map[string]float64, error) {
	rates, err := s.GetExchangeRates()
	if err != nil {
		return nil, err
	}

	result := make(map[string]float64)
	for currency, rate := range rates {
		result[currency] = usdAmount / rate
	}

	return result, nil
}

// GetCryptoPrice gets the price of a specific cryptocurrency in USD
func (s *ExchangeService) GetCryptoPrice(currency string) (float64, error) {
	rates, err := s.GetExchangeRates()
	if err != nil {
		return 0, err
	}

	price, exists := rates[currency]
	if !exists {
		return 0, fmt.Errorf("currency %s not supported", currency)
	}

	return price, nil
}
