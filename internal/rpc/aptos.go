package rpc

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"strings"
	"time"
)

// AptosClient handles RPC calls for Aptos blockchain
type AptosClient struct {
	*Client
}

// NewAptosClient creates a new Aptos RPC client
func NewAptosClient(rpcURL string, timeout time.Duration, maxRetries int) *AptosClient {
	baseClient := NewClient(rpcURL, timeout, maxRetries)
	return &AptosClient{
		Client: baseClient,
	}
}

// AptosAccountResource represents an Aptos account resource
type AptosAccountResource struct {
	Type string                 `json:"type"`
	Data map[string]interface{} `json:"data"`
}

// GetCoinBalance fetches coin balance for an Aptos address
func (a *AptosClient) GetCoinBalance(ctx context.Context, address, coinType string) (string, error) {
	// Normalize address - Aptos addresses should be 0x prefixed and padded to 64 chars
	address = strings.TrimPrefix(strings.ToLower(address), "0x")
	// Pad address to 64 characters if needed
	if len(address) < 64 {
		address = strings.Repeat("0", 64-len(address)) + address
	}
	address = "0x" + address

	// URL encode the resource type
	resourceType := fmt.Sprintf("0x1::coin::CoinStore<%s>", coinType)
	
	// Build URL - note: we need to URL encode the resource type
	url := fmt.Sprintf("%s/accounts/%s/resource/%s", 
		strings.TrimSuffix(a.rpcURL, "/"), 
		address, 
		resourceType,
	)

	// Make GET request
	body, err := a.Get(ctx, url)
	if err != nil {
		// If resource not found, balance is 0 (account doesn't have this coin)
		if strings.Contains(err.Error(), "404") || 
		   strings.Contains(err.Error(), "not found") ||
		   strings.Contains(err.Error(), "Resource not found") {
			return "0", nil
		}
		return "0", fmt.Errorf("failed to get Aptos resource: %w", err)
	}

	// Parse response
	var resource AptosAccountResource
	if err := json.Unmarshal(body, &resource); err != nil {
		return "0", fmt.Errorf("failed to parse Aptos response: %w", err)
	}

	// Extract balance from coin.value
	coin, ok := resource.Data["coin"].(map[string]interface{})
	if !ok {
		return "0", nil
	}

	value, ok := coin["value"].(string)
	if !ok {
		// Sometimes it comes as a number
		if numValue, ok := coin["value"].(float64); ok {
			return fmt.Sprintf("%.0f", numValue), nil
		}
		return "0", nil
	}

	return value, nil
}

// GetCoinBalanceFormatted fetches and formats coin balance with decimals
func (a *AptosClient) GetCoinBalanceFormatted(ctx context.Context, address, coinType string, decimals int) (string, error) {
	balance, err := a.GetCoinBalance(ctx, address, coinType)
	if err != nil {
		return "0.00", err
	}

	// Convert balance to big.Float and divide by 10^decimals
	balanceBig := new(big.Int)
	balanceBig.SetString(balance, 10)

	divisor := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(decimals)), nil)
	
	balanceFloat := new(big.Float).SetInt(balanceBig)
	divisorFloat := new(big.Float).SetInt(divisor)
	
	result := new(big.Float).Quo(balanceFloat, divisorFloat)
	
	// Format to 2 decimal places
	return result.Text('f', 2), nil
}

// GetAccount gets account information
func (a *AptosClient) GetAccount(ctx context.Context, address string) (map[string]interface{}, error) {
	// Normalize address
	address = strings.TrimPrefix(strings.ToLower(address), "0x")
	if !strings.HasPrefix(address, "0x") {
		address = "0x" + address
	}

	url := fmt.Sprintf("%s/accounts/%s", strings.TrimSuffix(a.rpcURL, "/"), address)
	
	body, err := a.Get(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("failed to get Aptos account: %w", err)
	}

	var account map[string]interface{}
	if err := json.Unmarshal(body, &account); err != nil {
		return nil, fmt.Errorf("failed to parse account: %w", err)
	}

	return account, nil
}