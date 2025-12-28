package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

 "github.com/joho/godotenv"
)

// Config holds all application configuration
type Config struct {
	Server     ServerConfig
	Redis      RedisConfig
	RateLimit  RateLimitConfig
	WorkerPool WorkerPoolConfig
	RPC        RPCConfig
	Chains     ChainsConfig
}

// ServerConfig holds HTTP server configuration
type ServerConfig struct {
	Port     string
	Env      string
	LogLevel string
}

// RedisConfig holds Redis connection configuration
type RedisConfig struct {
	Host     string
	Port     string
	Password string
	DB       int
	PoolSize int
	CacheTTL time.Duration
}

// RateLimitConfig holds rate limiting configuration
type RateLimitConfig struct {
	RequestsPerMinute int
	BatchMaxAddresses int
}

// WorkerPoolConfig holds worker pool configuration
type WorkerPoolConfig struct {
	MaxWorkers int
	QueueSize  int
}

// RPCConfig holds RPC client configuration
type RPCConfig struct {
	Timeout    time.Duration
	MaxRetries int
}

// ChainsConfig holds blockchain-specific configuration
type ChainsConfig struct {
	Ethereum EthereumConfig
	Polygon  PolygonConfig
	Base     BaseConfig
	Aptos    AptosConfig
	Solana   SolanaConfig
}

// EthereumConfig holds Ethereum configuration
type EthereumConfig struct {
	RPCURL       string
	USDCAddress  string
	USDTAddress  string
	USDSAddress string
}

// PolygonConfig holds Polygon configuration
type PolygonConfig struct {
	RPCURL       string
	USDCAddress  string
	USDTAddress  string
	USDSAddress string
}

// BaseConfig holds Base configuration
type BaseConfig struct {
	RPCURL       string
	USDCAddress  string
	USDTAddress  string
	USDSAddress string
}

// AptosConfig holds Aptos configuration
type AptosConfig struct {
	RPCURL   string
	USDCType string
	USDTType string
}

// SolanaConfig holds Solana configuration
type SolanaConfig struct {
	RPCURL   string
	USDCMint string
	USDTMint string
}

// Load reads configuration from environment variables
func Load() (*Config, error) {
	_ = godotenv.Load()
	cfg := &Config{
		Server: ServerConfig{
			Port:     getEnv("PORT", "8080"),
			Env:      getEnv("ENV", "development"),
			LogLevel: getEnv("LOG_LEVEL", "info"),
		},
		Redis: RedisConfig{
			Host:     getEnv("REDIS_HOST", "localhost"),
			Port:     getEnv("REDIS_PORT", "6379"),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       getEnvAsInt("REDIS_DB", 0),
			PoolSize: getEnvAsInt("REDIS_POOL_SIZE", 10),
			CacheTTL: time.Duration(getEnvAsInt("CACHE_TTL_SECONDS", 300)) * time.Second,
		},
		RateLimit: RateLimitConfig{
			RequestsPerMinute: getEnvAsInt("RATE_LIMIT_PER_MINUTE", 100),
			BatchMaxAddresses: getEnvAsInt("BATCH_MAX_ADDRESSES", 1000),
		},
		WorkerPool: WorkerPoolConfig{
			MaxWorkers: getEnvAsInt("MAX_WORKERS", 50),
			QueueSize:  getEnvAsInt("WORKER_QUEUE_SIZE", 1000),
		},
		RPC: RPCConfig{
			Timeout:    time.Duration(getEnvAsInt("RPC_TIMEOUT_SECONDS", 10)) * time.Second,
			MaxRetries: getEnvAsInt("RPC_MAX_RETRIES", 3),
		},
		Chains: ChainsConfig{
			Ethereum: EthereumConfig{
				RPCURL:       getEnv("ETHEREUM_RPC_URL", ""),
				USDCAddress:  getEnv("ETH_USDC_ADDRESS", "0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48"),
				USDTAddress:  getEnv("ETH_USDT_ADDRESS", "0xdAC17F958D2ee523a2206206994597C13D831ec7"),
				USDSAddress: getEnv("ETH_USDS_ADDRESS", "0xBcca60bB61934080951369a648Fb03DF4F96263C"),
			},
			Polygon: PolygonConfig{
				RPCURL:       getEnv("POLYGON_RPC_URL", ""),
				USDCAddress:  getEnv("POLYGON_USDC_ADDRESS", "0x2791Bca1f2de4661ED88A30C99A7a9449Aa84174"),
				USDTAddress:  getEnv("POLYGON_USDT_ADDRESS", "0xc2132D05D31c914a87C6611C10748AEb04B58e8F"),
				USDSAddress: getEnv("POLYGON_USDS_ADDRESS", "0x625E7708f30cA75bfd92586e17077590C60eb4cD"),
			},
			Base: BaseConfig{
				RPCURL:       getEnv("BASE_RPC_URL", ""),
				USDCAddress:  getEnv("BASE_USDC_ADDRESS", "0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913"),
				USDTAddress:  getEnv("BASE_USDT_ADDRESS", "0xfde4C96c8593536E31F229EA8f37b2ADa2699bb2"),
				USDSAddress: getEnv("BASE_USDS_ADDRESS", "0x0000000000000000000000000000000000000000"),
			},
			Aptos: AptosConfig{
				RPCURL:   getEnv("APTOS_RPC_URL", "https://fullnode.mainnet.aptoslabs.com/v1"),
				USDCType: getEnv("APTOS_USDC_TYPE", ""),
				USDTType: getEnv("APTOS_USDT_TYPE", ""),
			},
			Solana: SolanaConfig{
				RPCURL:   getEnv("SOLANA_RPC_URL", "https://api.mainnet-beta.solana.com"),
				USDCMint: getEnv("SOLANA_USDC_MINT", "EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v"),
				USDTMint: getEnv("SOLANA_USDT_MINT", "Es9vMFrzaCERmJfrF4H2FYD4KCoNkY11McCe8BenwNYB"),
			},
		},
	}

	// Validate required configuration
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("configuration validation failed: %w", err)
	}

	return cfg, nil
}

// Validate checks if required configuration is present
func (c *Config) Validate() error {
	// Check at least one chain RPC is configured
	if c.Chains.Ethereum.RPCURL == "" &&
		c.Chains.Polygon.RPCURL == "" &&
		c.Chains.Base.RPCURL == "" {
		return fmt.Errorf("at least one EVM chain RPC URL must be configured")
	}

	return nil
}

// Helper functions to read environment variables

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}

	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return defaultValue
	}

	return value
}
