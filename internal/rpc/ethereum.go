package rpc

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"strings"
	"time"
)

// EVMClient handles RPC calls for EVM-compatible chains (Ethereum, Polygon, Base)
type EVMClient struct {
	*Client
	chainName string
}

// NewEVMClient creates a new EVM RPC client
func NewEVMClient(chainName, rpcURL string, timeout time.Duration, maxRetries int) *EVMClient {
	baseClient := NewClient(rpcURL, timeout, maxRetries)
	return &EVMClient{
		Client:    baseClient,
		chainName: chainName,
	}
}

// GetERC20Balance fetches ERC-20 token balance for an address
func (e *EVMClient) GetERC20Balance(ctx context.Context, tokenAddress, walletAddress string) (string, error) {
	// ERC-20 balanceOf function signature: balanceOf(address)
	// Function selector: 0x70a08231
	// Parameter: address (32 bytes, left-padded)

	// Remove 0x prefix from wallet address and pad to 32 bytes
	walletAddr := strings.TrimPrefix(strings.ToLower(walletAddress), "0x")
	if len(walletAddr) != 40 {
		return "0", fmt.Errorf("invalid wallet address length: %s", walletAddress)
	}

	// Construct the data parameter
	data := "0x70a08231" + strings.Repeat("0", 24) + walletAddr

	// Make eth_call
	params := []interface{}{
		map[string]string{
			"to":   tokenAddress,
			"data": data,
		},
		"latest",
	}

	result, err := e.Call(ctx, "eth_call", params)
	if err != nil {
		return "0", fmt.Errorf("eth_call failed for %s: %w", e.chainName, err)
	}

	// Parse the result
	var hexResult string
	if err := json.Unmarshal(result, &hexResult); err != nil {
		return "0", fmt.Errorf("failed to parse result: %w", err)
	}

	// Remove 0x prefix and convert to decimal
	hexResult = strings.TrimPrefix(hexResult, "0x")
	if hexResult == "" || hexResult == "0" {
		return "0", nil
	}

	// Convert hex to big.Int
	balance := new(big.Int)
	balance, ok := balance.SetString(hexResult, 16)
	if !ok {
		return "0", fmt.Errorf("failed to parse balance hex: %s", hexResult)
	}

	return balance.String(), nil
}

// GetERC20BalanceFormatted fetches and formats ERC-20 balance with decimals
func (e *EVMClient) GetERC20BalanceFormatted(ctx context.Context, tokenAddress, walletAddress string, decimals int) (string, error) {
	balance, err := e.GetERC20Balance(ctx, tokenAddress, walletAddress)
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

// GetBlockNumber gets the current block number
func (e *EVMClient) GetBlockNumber(ctx context.Context) (uint64, error) {
	result, err := e.Call(ctx, "eth_blockNumber", []interface{}{})
	if err != nil {
		return 0, fmt.Errorf("failed to get block number: %w", err)
	}

	var hexNumber string
	if err := json.Unmarshal(result, &hexNumber); err != nil {
		return 0, fmt.Errorf("failed to parse block number: %w", err)
	}

	// Convert hex to uint64
	hexNumber = strings.TrimPrefix(hexNumber, "0x")
	blockNum, err := hex.DecodeString(hexNumber)
	if err != nil {
		return 0, fmt.Errorf("failed to decode block number: %w", err)
	}

	return new(big.Int).SetBytes(blockNum).Uint64(), nil
}

// GetChainID gets the chain ID
func (e *EVMClient) GetChainID(ctx context.Context) (string, error) {
	result, err := e.Call(ctx, "eth_chainId", []interface{}{})
	if err != nil {
		return "", fmt.Errorf("failed to get chain ID: %w", err)
	}

	var chainID string
	if err := json.Unmarshal(result, &chainID); err != nil {
		return "", fmt.Errorf("failed to parse chain ID: %w", err)
	}

	return chainID, nil
}
