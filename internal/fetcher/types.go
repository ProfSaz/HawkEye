package fetcher

import (
	"context"

	"github.com/profsaz/hawk-eye-aggregator/internal/models"
)

// ChainFetcher defines the interface for chain-specific balance fetchers
type ChainFetcher interface {
	FetchBalances(ctx context.Context, address string) ([]*models.BalanceResult, error)
	GetChainName() string
}

// FetchJob represents a job to fetch balances
type FetchJob struct {
	Chain   string
	Address string
	Token   string
}

// FetchResult represents the result of a fetch job
type FetchResult struct {
	Job     FetchJob
	Balance string
	Error   error
}

// Token decimals for formatting
const (
	USDCDecimals  = 6
	USDTDecimals  = 6
	USDSDecimals = 18
)

// Common token names
const (
	TokenUSDC  = "usdc"
	TokenUSDT  = "usdt"
	TokenUSDS = "usds"
)

func GetTokenDecimals(tokenName string) int {
	switch tokenName {
	case TokenUSDC:
		return USDCDecimals
	case TokenUSDT:
		return USDTDecimals
	case TokenUSDS:
		return USDSDecimals
	default:
		return 6 // Safe default
	}
}