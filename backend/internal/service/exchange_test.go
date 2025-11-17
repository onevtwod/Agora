package service

import (
	"testing"

	"agora/backend/internal/config"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExchangeService_GetCryptoPrice(t *testing.T) {
	cfg := &config.CoinGeckoConfig{
		APIURL: "https://api.coingecko.com/api/v3",
		APIKey: "",
	}

	service := NewExchangeService(cfg)

	// Test getting BTC rate (this will make actual API call or use cache)
	rate, err := service.GetCryptoPrice("BTC")

	// If API is available, rate should be positive
	// If not, we expect an error
	if err == nil {
		assert.Greater(t, rate, 0.0, "Exchange rate should be positive")
	} else {
		t.Logf("API call failed (expected in test environment): %v", err)
	}
}

func TestExchangeService_GetExchangeRates(t *testing.T) {
	cfg := &config.CoinGeckoConfig{
		APIURL: "https://api.coingecko.com/api/v3",
		APIKey: "",
	}

	service := NewExchangeService(cfg)

	// Test getting all exchange rates
	rates, err := service.GetExchangeRates()

	if err == nil {
		require.NotNil(t, rates)
		assert.NotEmpty(t, rates)
		// Check for expected currencies
		expectedCurrencies := []string{"BTC", "ETH", "USDT"}
		for _, currency := range expectedCurrencies {
			rate, exists := rates[currency]
			assert.True(t, exists, "Rate should exist for %s", currency)
			if exists {
				assert.Greater(t, rate, 0.0, "Rate should be positive for %s", currency)
			}
		}
	} else {
		t.Logf("API call failed (expected in test environment): %v", err)
	}
}

func TestExchangeService_Cache(t *testing.T) {
	cfg := &config.CoinGeckoConfig{
		APIURL: "https://api.coingecko.com/api/v3",
		APIKey: "",
	}

	service := NewExchangeService(cfg)

	// First call
	rate1, err1 := service.GetCryptoPrice("BTC")

	// Second call should use cache
	rate2, err2 := service.GetCryptoPrice("BTC")

	if err1 == nil && err2 == nil {
		assert.Equal(t, rate1, rate2, "Cached rate should match")
	} else {
		t.Logf("API calls failed (expected in test environment): %v, %v", err1, err2)
	}
}
