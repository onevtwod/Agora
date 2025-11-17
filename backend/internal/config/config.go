package config

import (
	"fmt"
	"log"

	"github.com/spf13/viper"
)

// Config holds all configuration for the application
type Config struct {
	Server       ServerConfig       `mapstructure:"server"`
	Database     DatabaseConfig     `mapstructure:"database"`
	JWT          JWTConfig          `mapstructure:"jwt"`
	CloudStorage CloudStorageConfig `mapstructure:"cloud_storage"`
	Blockchain   BlockchainConfig   `mapstructure:"blockchain"`
	CoinGecko    CoinGeckoConfig    `mapstructure:"coingecko"`
	Notification NotificationConfig `mapstructure:"notification"`
}

// ServerConfig holds server configuration
type ServerConfig struct {
	Port         string `mapstructure:"port"`
	Host         string `mapstructure:"host"`
	Environment  string `mapstructure:"environment"`
	ReadTimeout  int    `mapstructure:"read_timeout"`
	WriteTimeout int    `mapstructure:"write_timeout"`
}

// DatabaseConfig holds database configuration
type DatabaseConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	DBName   string `mapstructure:"dbname"`
	SSLMode  string `mapstructure:"sslmode"`
}

// JWTConfig holds JWT configuration
type JWTConfig struct {
	Secret                 string `mapstructure:"secret"`
	ExpirationHours        int    `mapstructure:"expiration_hours"`
	RefreshExpirationHours int    `mapstructure:"refresh_expiration_hours"`
}

// CloudStorageConfig holds cloud storage configuration
type CloudStorageConfig struct {
	Provider  string `mapstructure:"provider"` // s3, cloudinary
	Region    string `mapstructure:"region"`
	Bucket    string `mapstructure:"bucket"`
	AccessKey string `mapstructure:"access_key"`
	SecretKey string `mapstructure:"secret_key"`
	Endpoint  string `mapstructure:"endpoint"`
	BaseURL   string `mapstructure:"base_url"`
}

// BlockchainConfig holds blockchain configuration
type BlockchainConfig struct {
	Bitcoin  BitcoinConfig  `mapstructure:"bitcoin"`
	Ethereum EthereumConfig `mapstructure:"ethereum"`
	USDT     USDTConfig     `mapstructure:"usdt"`
}

// BitcoinConfig holds Bitcoin configuration
type BitcoinConfig struct {
	Network       string `mapstructure:"network"` // mainnet, testnet
	RPCURL        string `mapstructure:"rpc_url"`
	RPCUser       string `mapstructure:"rpc_user"`
	RPCPassword   string `mapstructure:"rpc_password"`
	Confirmations int    `mapstructure:"confirmations"`
}

// EthereumConfig holds Ethereum configuration
type EthereumConfig struct {
	Network       string `mapstructure:"network"` // mainnet, testnet
	RPCURL        string `mapstructure:"rpc_url"`
	PrivateKey    string `mapstructure:"private_key"`
	Confirmations int    `mapstructure:"confirmations"`
}

// USDTConfig holds USDT configuration
type USDTConfig struct {
	Network         string `mapstructure:"network"` // mainnet, testnet
	ContractAddress string `mapstructure:"contract_address"`
	RPCURL          string `mapstructure:"rpc_url"`
	Confirmations   int    `mapstructure:"confirmations"`
}

// CoinGeckoConfig holds CoinGecko API configuration
type CoinGeckoConfig struct {
	APIURL string `mapstructure:"api_url"`
	APIKey string `mapstructure:"api_key"`
}

// NotificationConfig holds notification system configuration
type NotificationConfig struct {
	FCM       FCMConfig       `mapstructure:"fcm"`
	SES       SESConfig       `mapstructure:"ses"`
	SNS       SNSConfig       `mapstructure:"sns"`
	WebSocket WebSocketConfig `mapstructure:"websocket"`
	Queue     QueueConfig     `mapstructure:"queue"`
}

// FCMConfig holds Firebase Cloud Messaging configuration
type FCMConfig struct {
	ServerKey string `mapstructure:"server_key"`
	ProjectID string `mapstructure:"project_id"`
}

// SESConfig holds AWS SES configuration
type SESConfig struct {
	Region    string `mapstructure:"region"`
	AccessKey string `mapstructure:"access_key"`
	SecretKey string `mapstructure:"secret_key"`
	FromEmail string `mapstructure:"from_email"`
}

// SNSConfig holds AWS SNS configuration
type SNSConfig struct {
	Region          string `mapstructure:"region"`
	AccessKey       string `mapstructure:"access_key"`
	SecretKey       string `mapstructure:"secret_key"`
	DefaultSenderID string `mapstructure:"default_sender_id"`
}

// WebSocketConfig holds WebSocket configuration
type WebSocketConfig struct {
	Enabled         bool   `mapstructure:"enabled"`
	Path            string `mapstructure:"path"`
	ReadBufferSize  int    `mapstructure:"read_buffer_size"`
	WriteBufferSize int    `mapstructure:"write_buffer_size"`
}

// QueueConfig holds notification queue configuration
type QueueConfig struct {
	Type          string `mapstructure:"type"` // memory, redis
	WorkerCount   int    `mapstructure:"worker_count"`
	RetryAttempts int    `mapstructure:"retry_attempts"`
}

// LoadConfig loads configuration from file and environment variables
func LoadConfig(path string) (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(path)
	viper.AddConfigPath(".")
	viper.AddConfigPath("./configs")

	// Set defaults
	setDefaults()

	// Read from environment variables
	viper.AutomaticEnv()
	viper.SetEnvPrefix("APP")

	// Read config file
	if err := viper.ReadInConfig(); err != nil {
		log.Printf("Warning: Could not read config file: %v. Using defaults and environment variables.", err)
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("error unmarshaling config: %w", err)
	}

	return &config, nil
}

// Validate validates the configuration
func (c *Config) Validate() error {
	// In development, allow default secret with warning
	if c.Server.Environment == "production" {
		if c.JWT.Secret == "" || c.JWT.Secret == "your-secret-key-change-in-production" {
			return fmt.Errorf("JWT secret is required and must be changed from default in production")
		}
	} else {
		// Development: use default if not set
		if c.JWT.Secret == "" {
			c.JWT.Secret = "your-secret-key-change-in-production"
		}
	}

	if c.Database.Host == "" {
		return fmt.Errorf("database host is required")
	}

	if c.Database.DBName == "" {
		return fmt.Errorf("database name is required")
	}

	if c.Server.Port == "" {
		return fmt.Errorf("server port is required")
	}

	return nil
}

// setDefaults sets default configuration values
func setDefaults() {
	// Server defaults
	viper.SetDefault("server.port", "8080")
	viper.SetDefault("server.host", "0.0.0.0")
	viper.SetDefault("server.environment", "development")
	viper.SetDefault("server.read_timeout", 30)
	viper.SetDefault("server.write_timeout", 30)

	// Database defaults
	viper.SetDefault("database.host", "localhost")
	viper.SetDefault("database.port", 5432)
	viper.SetDefault("database.sslmode", "disable")

	// JWT defaults
	viper.SetDefault("jwt.expiration_hours", 24)
	viper.SetDefault("jwt.refresh_expiration_hours", 168)

	// CoinGecko defaults
	viper.SetDefault("coingecko.api_url", "https://api.coingecko.com/api/v3")

	// Blockchain defaults
	viper.SetDefault("blockchain.bitcoin.network", "testnet")
	viper.SetDefault("blockchain.bitcoin.confirmations", 1)
	viper.SetDefault("blockchain.ethereum.network", "testnet")
	viper.SetDefault("blockchain.ethereum.confirmations", 12)
	viper.SetDefault("blockchain.usdt.network", "testnet")
	viper.SetDefault("blockchain.usdt.confirmations", 12)

	// Notification defaults
	viper.SetDefault("notification.websocket.enabled", true)
	viper.SetDefault("notification.websocket.path", "/ws/notifications")
	viper.SetDefault("notification.websocket.read_buffer_size", 1024)
	viper.SetDefault("notification.websocket.write_buffer_size", 1024)
	viper.SetDefault("notification.queue.type", "memory")
	viper.SetDefault("notification.queue.worker_count", 5)
	viper.SetDefault("notification.queue.retry_attempts", 3)
}

// GetDSN returns the database connection string
func (c *DatabaseConfig) GetDSN() string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Host, c.Port, c.User, c.Password, c.DBName, c.SSLMode)
}
