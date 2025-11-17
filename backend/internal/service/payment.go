package service

import (
	"context"
	"crypto/ecdsa"
	"encoding/base64"
	"fmt"
	"math/big"
	"time"

	"agora/backend/internal/config"
	"agora/backend/internal/repository"

	"github.com/btcsuite/btcd/chaincfg"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/skip2/go-qrcode"
)

// PaymentService handles blockchain payment operations
type PaymentService struct {
	bitcoinConfig  *config.BitcoinConfig
	ethereumConfig *config.EthereumConfig
	usdtConfig     *config.USDTConfig
	ethClient      *ethclient.Client
}

// PaymentAddress represents a payment address with QR code
type PaymentAddress struct {
	Address   string    `json:"address"`
	Amount    float64   `json:"amount"`
	Currency  string    `json:"currency"`
	QRCode    string    `json:"qrCode"`
	ExpiresAt time.Time `json:"expiresAt"`
}

// NewPaymentService creates a new payment service
func NewPaymentService(blockchainConfig *config.BlockchainConfig) (*PaymentService, error) {
	service := &PaymentService{
		bitcoinConfig:  &blockchainConfig.Bitcoin,
		ethereumConfig: &blockchainConfig.Ethereum,
		usdtConfig:     &blockchainConfig.USDT,
	}

	// Initialize Ethereum client if RPC URL is provided
	if blockchainConfig.Ethereum.RPCURL != "" {
		client, err := ethclient.Dial(blockchainConfig.Ethereum.RPCURL)
		if err != nil {
			return nil, fmt.Errorf("failed to connect to Ethereum RPC: %w", err)
		}
		service.ethClient = client
	}

	return service, nil
}

// GeneratePaymentAddress generates a payment address for a given currency
func (s *PaymentService) GeneratePaymentAddress(currency string, amount float64, expiresInMinutes int) (*PaymentAddress, error) {
	var address string
	var err error

	switch currency {
	case "BTC":
		address, err = s.generateBitcoinAddress()
	case "ETH":
		address, err = s.generateEthereumAddress()
	case "USDT":
		address, err = s.generateUSDTAddress()
	default:
		return nil, fmt.Errorf("unsupported currency: %s", currency)
	}

	if err != nil {
		return nil, err
	}

	// Generate QR code
	qrData := fmt.Sprintf("%s:%s?amount=%f", currency, address, amount)
	qrCode, err := qrcode.Encode(qrData, qrcode.Medium, 256)
	if err != nil {
		return nil, fmt.Errorf("failed to generate QR code: %w", err)
	}

	qrCodeBase64 := base64.StdEncoding.EncodeToString(qrCode)

	return &PaymentAddress{
		Address:   address,
		Amount:    amount,
		Currency:  currency,
		QRCode:    qrCodeBase64,
		ExpiresAt: time.Now().Add(time.Duration(expiresInMinutes) * time.Minute),
	}, nil
}

// VerifyPayment verifies a payment transaction
// Note: This method signature matches the interface but implementation may need adjustment
func (s *PaymentService) VerifyPayment(orderID, currency, transactionID string) (bool, int, error) {
	// Get payment record to get address and amount
	paymentRepo := repository.NewPaymentRepository()
	payment, err := paymentRepo.GetByOrderID(orderID)
	if err != nil {
		return false, 0, fmt.Errorf("payment not found: %w", err)
	}

	address := payment.Address
	amount := payment.Amount
	switch currency {
	case "BTC":
		return s.verifyBitcoinPayment(address, transactionID, amount)
	case "ETH":
		return s.verifyEthereumPayment(address, transactionID, amount)
	case "USDT":
		return s.verifyUSDTPayment(address, transactionID, amount)
	default:
		return false, 0, fmt.Errorf("unsupported currency: %s", currency)
	}
}

// generateBitcoinAddress generates a Bitcoin address
func (s *PaymentService) generateBitcoinAddress() (string, error) {
	// Generate a new private key
	privKey, err := crypto.GenerateKey()
	if err != nil {
		return "", fmt.Errorf("failed to generate private key: %w", err)
	}

	// Get public key
	pubKey := privKey.Public().(*ecdsa.PublicKey)
	pubKeyBytes := crypto.FromECDSAPub(pubKey)

	// Hash public key (SHA256 + RIPEMD160)
	// Note: This is a simplified version. In production, use proper Bitcoin address generation
	hash := crypto.Keccak256Hash(pubKeyBytes)

	// Select network params
	var params *chaincfg.Params
	if s.bitcoinConfig.Network == "mainnet" {
		params = &chaincfg.MainNetParams
	} else {
		params = &chaincfg.TestNet3Params
	}

	// Generate address (simplified - in production use proper Bitcoin address generation)
	// For now, generate a test address format
	address := fmt.Sprintf("tb1q%x", hash[:20]) // Simplified testnet address

	// In production, you would:
	// 1. Use btcutil.NewAddressPubKeyHash or btcutil.NewAddressWitnessPubKeyHash
	// 2. Properly hash the public key with SHA256 and RIPEMD160
	// 3. Add checksum and encode in base58 or bech32

	_ = params // Use params to avoid unused variable

	return address, nil
}

// generateEthereumAddress generates an Ethereum address
func (s *PaymentService) generateEthereumAddress() (string, error) {
	// Generate a new private key
	privKey, err := crypto.GenerateKey()
	if err != nil {
		return "", fmt.Errorf("failed to generate private key: %w", err)
	}

	// Get public key
	pubKey := privKey.Public()
	pubKeyECDSA, ok := pubKey.(*ecdsa.PublicKey)
	if !ok {
		return "", fmt.Errorf("failed to cast public key")
	}

	// Generate address
	address := crypto.PubkeyToAddress(*pubKeyECDSA)
	return address.Hex(), nil
}

// generateUSDTAddress generates a USDT address (same as Ethereum)
func (s *PaymentService) generateUSDTAddress() (string, error) {
	return s.generateEthereumAddress()
}

// verifyBitcoinPayment verifies a Bitcoin payment
func (s *PaymentService) verifyBitcoinPayment(address, transactionID string, amount float64) (bool, int, error) {
	// TODO: Implement actual Bitcoin transaction verification
	// This would require connecting to a Bitcoin node or using a blockchain explorer API
	// For now, return a placeholder implementation

	// In production, you would:
	// 1. Connect to Bitcoin RPC node
	// 2. Get transaction details
	// 3. Verify transaction is confirmed
	// 4. Check confirmations count
	// 5. Verify amount matches

	return false, 0, fmt.Errorf("Bitcoin verification not fully implemented")
}

// verifyEthereumPayment verifies an Ethereum payment
func (s *PaymentService) verifyEthereumPayment(address, transactionID string, amount float64) (bool, int, error) {
	if s.ethClient == nil {
		return false, 0, fmt.Errorf("Ethereum client not initialized")
	}

	ctx := context.Background()

	// Get transaction receipt
	txHash := common.HexToHash(transactionID)
	receipt, err := s.ethClient.TransactionReceipt(ctx, txHash)
	if err != nil {
		return false, 0, fmt.Errorf("failed to get transaction receipt: %w", err)
	}

	// Get transaction details
	tx, _, err := s.ethClient.TransactionByHash(ctx, txHash)
	if err != nil {
		return false, 0, fmt.Errorf("failed to get transaction: %w", err)
	}

	// Verify recipient address matches
	to := tx.To()
	if to == nil || to.Hex() != address {
		return false, 0, fmt.Errorf("transaction recipient does not match")
	}

	// Get current block number for confirmations
	header, err := s.ethClient.HeaderByNumber(ctx, nil)
	if err != nil {
		return false, 0, fmt.Errorf("failed to get current block: %w", err)
	}

	confirmations := int(header.Number.Int64() - receipt.BlockNumber.Int64() + 1)

	// Verify amount (convert from wei to ETH)
	value := new(big.Float).Quo(new(big.Float).SetInt(tx.Value()), big.NewFloat(1e18))
	expectedAmount := big.NewFloat(amount)

	// Check if amount matches (with small tolerance)
	diff := new(big.Float).Sub(value, expectedAmount)
	diff.Abs(diff)
	if diff.Cmp(big.NewFloat(0.0001)) > 0 {
		return false, confirmations, fmt.Errorf("transaction amount does not match")
	}

	confirmed := confirmations >= s.ethereumConfig.Confirmations
	return confirmed, confirmations, nil
}

// verifyUSDTPayment verifies a USDT payment
func (s *PaymentService) verifyUSDTPayment(address, transactionID string, amount float64) (bool, int, error) {
	// USDT is an ERC-20 token, so we need to check token transfers
	// This requires parsing the transaction logs for Transfer events
	// For now, return a placeholder

	// In production, you would:
	// 1. Get transaction receipt
	// 2. Parse logs for Transfer events
	// 3. Verify the contract address matches USDT contract
	// 4. Verify recipient and amount

	return false, 0, fmt.Errorf("USDT verification not fully implemented")
}

// GetRequiredConfirmations returns the required confirmations for a currency
func (s *PaymentService) GetRequiredConfirmations(currency string) int {
	switch currency {
	case "BTC":
		return s.bitcoinConfig.Confirmations
	case "ETH":
		return s.ethereumConfig.Confirmations
	case "USDT":
		return s.usdtConfig.Confirmations
	default:
		return 1
	}
}

// GetSupportedCurrencies returns list of supported currencies
func (s *PaymentService) GetSupportedCurrencies() []string {
	return []string{"BTC", "ETH", "USDT", "USDC", "BNB"}
}

// GetPaymentStatus retrieves the payment status for an order
func (s *PaymentService) GetPaymentStatus(orderID string) (string, error) {
	paymentRepo := repository.NewPaymentRepository()
	payment, err := paymentRepo.GetByOrderID(orderID)
	if err != nil {
		return "", fmt.Errorf("payment not found: %w", err)
	}
	return string(payment.Status), nil
}
