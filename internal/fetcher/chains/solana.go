package chains

import (
	"context"
	"fmt"
	"sync"

	"github.com/profsaz/hawk-eye-aggregator/internal/config"
	"github.com/profsaz/hawk-eye-aggregator/internal/models"
	"github.com/profsaz/hawk-eye-aggregator/internal/rpc"
	tokenDecimal "github.com/profsaz/hawk-eye-aggregator/pkg/tokens"

)

// SolanaFetcher fetches balances from Solana
type SolanaFetcher struct {
	client *rpc.SolanaClient
	config config.SolanaConfig
}

// NewSolanaFetcher creates a new Solana fetcher
func NewSolanaFetcher(client *rpc.SolanaClient, cfg config.SolanaConfig) *SolanaFetcher {
	return &SolanaFetcher{
		client: client,
		config: cfg,
	}
}

// FetchBalances fetches all stablecoin balances for an address
func (s *SolanaFetcher) FetchBalances(ctx context.Context, address string) ([]*models.BalanceResult, error) {
	results := make([]*models.BalanceResult, 0, 2)
	var mu sync.Mutex
	var wg sync.WaitGroup

	tokens := []struct {
		name string
		mint string
	}{
		{"usdc", s.config.USDCMint},
		{"usdt", s.config.USDTMint},
	}

	for _, token := range tokens {
		wg.Add(1)
		go func(tokenName, mintAddr string) {
			defer wg.Done()

			result := &models.BalanceResult{
				Chain:   "solana",
				Address: address,
				Token:   tokenName,
				Balance: "0.00",
			}

			decimals := tokenDecimal.GetDecimals(tokenName)

			balance, err := s.client.GetTokenBalanceFormatted(ctx, address, mintAddr, decimals)
			if err != nil {
				result.Error = fmt.Errorf("failed to fetch %s: %w", tokenName, err)
			} else {
				result.Balance = balance
			}

			mu.Lock()
			results = append(results, result)
			mu.Unlock()
		}(token.name, token.mint)
	}

	wg.Wait()
	return results, nil
}

// GetChainName returns the chain name
func (s *SolanaFetcher) GetChainName() string {
	return "solana"
}
