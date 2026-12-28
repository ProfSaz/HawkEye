package chains

import (
	"context"
	"fmt"
	"sync"

	"github.com/ProfSaz/HawkEye/internal/config"
	"github.com/ProfSaz/HawkEye/internal/models"
	"github.com/ProfSaz/HawkEye/internal/rpc"
	tokenDecimal "github.com/ProfSaz/HawkEye/pkg/tokens"
)

// PolygonFetcher fetches balances from Polygon
type PolygonFetcher struct {
	client *rpc.EVMClient
	config config.PolygonConfig
}

// NewPolygonFetcher creates a new Polygon fetcher
func NewPolygonFetcher(client *rpc.EVMClient, cfg config.PolygonConfig) *PolygonFetcher {
	return &PolygonFetcher{
		client: client,
		config: cfg,
	}
}

// FetchBalances fetches all stablecoin balances for an address
func (p *PolygonFetcher) FetchBalances(ctx context.Context, address string) ([]*models.BalanceResult, error) {
	results := make([]*models.BalanceResult, 0, 3)
	var mu sync.Mutex
	var wg sync.WaitGroup

	tokens := []struct {
		name    string
		address string
	}{
		{"usdc", p.config.USDCAddress},
		{"usdt", p.config.USDTAddress},
		{"usds", p.config.USDSAddress},
	}

	for _, token := range tokens {
		// Skip if token address is not configured
		if token.address == "" {
			continue
		}

		wg.Add(1)
		go func(tokenName, tokenAddr string) {
			defer wg.Done()

			result := &models.BalanceResult{
				Chain:   "polygon",
				Address: address,
				Token:   tokenName,
				Balance: "0.00",
			}

			decimals := tokenDecimal.GetDecimals(tokenName)

			balance, err := p.client.GetERC20BalanceFormatted(ctx, tokenAddr, address, decimals)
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
func (p *PolygonFetcher) GetChainName() string {
	return "polygon"
}
