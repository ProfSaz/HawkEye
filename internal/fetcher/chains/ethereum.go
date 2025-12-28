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

// EthereumFetcher fetches balances from Ethereum
type EthereumFetcher struct {
	client *rpc.EVMClient
	config config.EthereumConfig
}

// NewEthereumFetcher creates a new Ethereum fetcher
func NewEthereumFetcher(client *rpc.EVMClient, cfg config.EthereumConfig) *EthereumFetcher {
	return &EthereumFetcher{
		client: client,
		config: cfg,
	}
}

// FetchBalances fetches all stablecoin balances for an address
func (e *EthereumFetcher) FetchBalances(ctx context.Context, address string) ([]*models.BalanceResult, error) {
	results := make([]*models.BalanceResult, 0, 3)
	var mu sync.Mutex
	var wg sync.WaitGroup

	// Fetch USDC, USDT, and USDS concurrently
	tokens := []struct {
		name    string
		address string
	}{
		{"usdc", e.config.USDCAddress},
		{"usdt", e.config.USDTAddress},
		{"usds", e.config.USDSAddress},
	}

	for _, token := range tokens {
		wg.Add(1)
		go func(tokenName, tokenAddr string) {
			defer wg.Done()

			result := &models.BalanceResult{
				Chain:   "ethereum",
				Address: address,
				Token:   tokenName,
				Balance: "0.00",
			}

			// Determine decimals based on token
			decimals := tokenDecimal.GetDecimals(tokenName)


			balance, err := e.client.GetERC20BalanceFormatted(ctx, tokenAddr, address, decimals)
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
func (e *EthereumFetcher) GetChainName() string {
	return "ethereum"
}
