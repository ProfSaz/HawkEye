package chains

import (
	"context"
	"fmt"
	"sync"

	"github.com/profsaz/hawk-eye-aggregator/internal/config"
	"github.com/profsaz/hawk-eye-aggregator/internal/models"
	"github.com/profsaz/hawk-eye-aggregator/internal/rpc"
)

// AptosFetcher fetches balances from Aptos
type AptosFetcher struct {
	client *rpc.AptosClient
	config config.AptosConfig
}

// NewAptosFetcher creates a new Aptos fetcher
func NewAptosFetcher(client *rpc.AptosClient, cfg config.AptosConfig) *AptosFetcher {
	return &AptosFetcher{
		client: client,
		config: cfg,
	}
}

// FetchBalances fetches all stablecoin balances for an address
func (a *AptosFetcher) FetchBalances(ctx context.Context, address string) ([]*models.BalanceResult, error) {
	results := make([]*models.BalanceResult, 0, 2)
	var mu sync.Mutex
	var wg sync.WaitGroup

	tokens := []struct {
		name     string
		coinType string
	}{
		{"usdc", a.config.USDCType},
		{"usdt", a.config.USDTType},
	}

	for _, token := range tokens {
		// Skip if token type is not configured
		if token.coinType == "" {
			result := &models.BalanceResult{
				Chain:   "aptos",
				Address: address,
				Token:   token.name,
				Balance: "0.00",
				Error:   fmt.Errorf("token %s not configured", token.name),
			}
			mu.Lock()
			results = append(results, result)
			mu.Unlock()
			continue
		}

		wg.Add(1)
		go func(tokenName, coinType string) {
			defer wg.Done()

			result := &models.BalanceResult{
				Chain:   "aptos",
				Address: address,
				Token:   tokenName,
				Balance: "0.00",
			}

			decimals := 6

			balance, err := a.client.GetCoinBalanceFormatted(ctx, address, coinType, decimals)
			if err != nil {
				result.Error = fmt.Errorf("failed to fetch %s: %w", tokenName, err)
			} else {
				result.Balance = balance
			}

			mu.Lock()
			results = append(results, result)
			mu.Unlock()
		}(token.name, token.coinType)
	}

	wg.Wait()
	return results, nil
}

// GetChainName returns the chain name
func (a *AptosFetcher) GetChainName() string {
	return "aptos"
}