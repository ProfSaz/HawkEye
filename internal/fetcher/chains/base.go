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

// BaseFetcher fetches balances from Base
type BaseFetcher struct {
	client *rpc.EVMClient
	config config.BaseConfig
}

// NewBaseFetcher creates a new Base fetcher
func NewBaseFetcher(client *rpc.EVMClient, cfg config.BaseConfig) *BaseFetcher {
	return &BaseFetcher{
		client: client,
		config: cfg,
	}
}

// FetchBalances fetches all stablecoin balances for an address
func (b *BaseFetcher) FetchBalances(ctx context.Context, address string) ([]*models.BalanceResult, error) {
	results := make([]*models.BalanceResult, 0, 3)
	var mu sync.Mutex
	var wg sync.WaitGroup

	tokens := []struct {
		name    string
		address string
	}{
		{"usdc", b.config.USDCAddress},
		{"usdt", b.config.USDTAddress},
		{"usds", b.config.USDSAddress},
	}

	for _, token := range tokens {
		// Skip if token address is not configured
		if token.address == "" || token.address == "0x0000000000000000000000000000000000000000" {
			continue
		}

		wg.Add(1)
		go func(tokenName, tokenAddr string) {
			defer wg.Done()

			result := &models.BalanceResult{
				Chain:   "base",
				Address: address,
				Token:   tokenName,
				Balance: "0.00",
			}

			decimals := tokenDecimal.GetDecimals(tokenName)

			balance, err := b.client.GetERC20BalanceFormatted(ctx, tokenAddr, address, decimals)
			if err != nil {
				result.Error = fmt.Errorf("failed to fetch %s: %w", tokenName, err)
			} else {
				result.Balance = balance
			}

			mu.Lock()
			results = append(results, result)
			mu.Unlock()
		}(token.name, token.address)
	}

	wg.Wait()
	return results, nil
}

// GetChainName returns the chain name
func (b *BaseFetcher) GetChainName() string {
	return "base"
}
