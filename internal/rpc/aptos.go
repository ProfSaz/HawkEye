package rpc

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/ProfSaz/HawkEye/pkg/utils"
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

// GetAccount gets account information
func (a *AptosClient) GetAccount(ctx context.Context, address string) (map[string]interface{}, error) {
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

// GetFungibleAssetBalance fetches fungible asset balance using view function
func (a *AptosClient) GetFungibleAssetBalance(ctx context.Context, ownerAddress, metadataAddress string) (string, error) {
	// Normalize addresses
	ownerAddress = utils.NormalizeAptosAddress(ownerAddress)
	metadataAddress = utils.NormalizeAptosAddress(metadataAddress)

	requestBody := map[string]interface{}{
		"function":       "0x1::primary_fungible_store::balance",
		"type_arguments": []string{"0x1::fungible_asset::Metadata"},
		"arguments":      []string{ownerAddress, metadataAddress},
	}

	url := fmt.Sprintf("%s/view", strings.TrimSuffix(a.rpcURL, "/"))

	respBody, err := a.Post(ctx, url, requestBody)
	if err != nil {
		if strings.Contains(err.Error(), "FUNCTION_EXECUTION_FAILURE") ||
			strings.Contains(err.Error(), "not found") {
			return "0", nil
		}
		return "0", fmt.Errorf("failed to get fungible asset balance: %w", err)
	}

	// Parse response
	var result []string
	if err := json.Unmarshal(respBody, &result); err != nil {
		return "0", fmt.Errorf("failed to parse response: %w", err)
	}

	if len(result) == 0 {
		return "0", nil
	}

	return result[0], nil
}

// GetFungibleAssetBalanceFormatted fetches and formats FA balance with decimals
func (a *AptosClient) GetFungibleAssetBalanceFormatted(ctx context.Context, address, assetAddress string, decimals int) (string, error) {
	balance, err := a.GetFungibleAssetBalance(ctx, address, assetAddress)
	if err != nil {
		return "0.00", err
	}

	balanceBig, ok := new(big.Int).SetString(balance, 10)
	if !ok {
		return "0", fmt.Errorf("invalid balance value %q", balance)
	}

	divisor := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(decimals)), nil)
	balanceFloat := new(big.Float).SetInt(balanceBig)
	divisorFloat := new(big.Float).SetInt(divisor)

	result := new(big.Float).Quo(balanceFloat, divisorFloat)
	return result.Text('f', decimals), nil
}
