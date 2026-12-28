package fetcher

import (
	"context"

	"github.com/ProfSaz/HawkEye/internal/models"
)

// ChainFetcher defines the interface for chain-specific balance fetchers
type ChainFetcher interface {
	FetchBalances(ctx context.Context, address string) ([]*models.BalanceResult, error)
	GetChainName() string
}

// FetchJob is one address on one chain. All its tokens are fetched together.
type FetchJob struct {
	Chain   string
	Address string
}

// FetchResult represents the result of a fetch job
type FetchResult struct {
	Job      FetchJob
	Balances []*models.BalanceResult
	Error    error
}

// Token decimals for formatting
const (
	USDCDecimals = 6
	USDTDecimals = 6
	USDSDecimals = 18
)

// Common token names
const (
	TokenUSDC = "usdc"
	TokenUSDT = "usdt"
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
