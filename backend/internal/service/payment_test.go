package service

import (
	"testing"

	"agora/backend/internal/config"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPaymentService_GetRequiredConfirmations(t *testing.T) {
	cfg := &config.BlockchainConfig{
		Bitcoin: config.BitcoinConfig{
			Confirmations: 1,
		},
		Ethereum: config.EthereumConfig{
			Confirmations: 12,
		},
		USDT: config.USDTConfig{
			Confirmations: 12,
		},
	}

	service, err := NewPaymentService(cfg)
	require.NoError(t, err)

	tests := []struct {
		currency string
		want     int
	}{
		{"BTC", 1},
		{"ETH", 12},
		{"USDT", 12},
		{"UNKNOWN", 1}, // Default
	}

	for _, tt := range tests {
		t.Run(tt.currency, func(t *testing.T) {
			got := service.GetRequiredConfirmations(tt.currency)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestPaymentService_GetSupportedCurrencies(t *testing.T) {
	cfg := &config.BlockchainConfig{}
	service, err := NewPaymentService(cfg)
	require.NoError(t, err)

	currencies := service.GetSupportedCurrencies()
	assert.NotEmpty(t, currencies)
	assert.Contains(t, currencies, "BTC")
	assert.Contains(t, currencies, "ETH")
	assert.Contains(t, currencies, "USDT")
}

func TestPaymentService_GeneratePaymentAddress(t *testing.T) {
	cfg := &config.BlockchainConfig{
		Bitcoin: config.BitcoinConfig{
			Network: "testnet",
		},
		Ethereum: config.EthereumConfig{
			Network: "testnet",
		},
		USDT: config.USDTConfig{
			Network: "testnet",
		},
	}

	service, err := NewPaymentService(cfg)
	require.NoError(t, err)

	tests := []struct {
		currency string
		amount   float64
		wantErr  bool
	}{
		{"BTC", 0.001, false},
		{"ETH", 0.01, false},
		{"USDT", 10.0, false},
		{"UNKNOWN", 10.0, true},
	}

	for _, tt := range tests {
		t.Run(tt.currency, func(t *testing.T) {
			addr, err := service.GeneratePaymentAddress(tt.currency, tt.amount, 60)
			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, addr)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, addr)
				assert.Equal(t, tt.currency, addr.Currency)
				assert.Equal(t, tt.amount, addr.Amount)
				assert.NotEmpty(t, addr.Address)
			}
		})
	}
}
