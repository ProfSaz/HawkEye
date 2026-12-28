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
	RPCURL      string
	USDCAddress string
	USDTAddress string
	USDSAddress string
}

// PolygonConfig holds Polygon configuration
type PolygonConfig struct {
	RPCURL      string
	USDCAddress string
	USDTAddress string
	USDSAddress string
}

// BaseConfig holds Base configuration
type BaseConfig struct {
	RPCURL      string
	USDCAddress string
	USDTAddress string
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
	USDSMint string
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
				RPCURL:      getEnv("ETHEREUM_RPC_URL", ""),
				USDCAddress: getEnv("ETH_USDC_ADDRESS", "0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48"),
				USDTAddress: getEnv("ETH_USDT_ADDRESS", "0xdAC17F958D2ee523a2206206994597C13D831ec7"),
				USDSAddress: getEnv("ETH_USDS_ADDRESS", "0xdc035d45d973e3ec169d2276ddab16f1e407384f"),
			},
			Polygon: PolygonConfig{
				RPCURL:      getEnv("POLYGON_RPC_URL", ""),
				USDCAddress: getEnv("POLYGON_USDC_ADDRESS", "0x3c499c542cef5e3811e1192ce70d8cc03d5c3359"),
				USDTAddress: getEnv("POLYGON_USDT_ADDRESS", "0xc2132D05D31c914a87C6611C10748AEb04B58e8F"),
				USDSAddress: getEnv("POLYGON_USDS_ADDRESS", ""),
			},
			Base: BaseConfig{
				RPCURL:      getEnv("BASE_RPC_URL", ""),
				USDCAddress: getEnv("BASE_USDC_ADDRESS", "0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913"),
				USDTAddress: getEnv("BASE_USDT_ADDRESS", "0xfde4C96c8593536E31F229EA8f37b2ADa2699bb2"),
				USDSAddress: getEnv("BASE_USDS_ADDRESS", "0x820c137fa70c8691f0e44dc420a5e53c168921dc"),
			},
			Aptos: AptosConfig{
				RPCURL:   getEnv("APTOS_RPC_URL", "https://fullnode.mainnet.aptoslabs.com/v1"),
				USDCType: getEnv("APTOS_USDC_TYPE", "0xbae207659db88bea0cbead6da0ed00aac12edcdda169e591cd41c94180b46f3b"),
				USDTType: getEnv("APTOS_USDT_TYPE", "0x357b0b74bc833e95a115ad22604854d6b0fca151cecd94111770e5d6ffc9dc2b"),
			},
			Solana: SolanaConfig{
				RPCURL:   getEnv("SOLANA_RPC_URL", "https://api.mainnet-beta.solana.com"),
				USDCMint: getEnv("SOLANA_USDC_MINT", "EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v"),
				USDTMint: getEnv("SOLANA_USDT_MINT", "Es9vMFrzaCERmJfrF4H2FYD4KCoNkY11McCe8BenwNYB"),
				USDSMint: getEnv("SOLANA_USDS_MINT", "USDSwr9ApdHk5bvJKMjzff41FfuX8bSxdKcR81vTwcA"),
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
