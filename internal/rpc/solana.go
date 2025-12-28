package rpc

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"time"
)

// SolanaClient handles RPC calls for Solana blockchain
type SolanaClient struct {
	*Client
}

// NewSolanaClient creates a new Solana RPC client
func NewSolanaClient(rpcURL string, timeout time.Duration, maxRetries int) *SolanaClient {
	baseClient := NewClient(rpcURL, timeout, maxRetries)
	return &SolanaClient{
		Client: baseClient,
	}
}

// SolanaTokenAccount represents a Solana token account
type SolanaTokenAccount struct {
	Account struct {
		Data struct {
			Parsed struct {
				Info struct {
					TokenAmount struct {
						Amount         string  `json:"amount"`
						Decimals       int     `json:"decimals"`
						UIAmount       float64 `json:"uiAmount"`
						UIAmountString string  `json:"uiAmountString"`
					} `json:"tokenAmount"`
				} `json:"info"`
			} `json:"parsed"`
		} `json:"data"`
	} `json:"account"`
}

// GetTokenBalance fetches SPL token balance for a Solana address
func (s *SolanaClient) GetTokenBalance(ctx context.Context, ownerAddress, mintAddress string) (string, error) {
	// Get token accounts by owner
	params := []interface{}{
		ownerAddress,
		map[string]interface{}{
			"mint": mintAddress,
		},
		map[string]interface{}{
			"encoding": "jsonParsed",
		},
	}

	result, err := s.Call(ctx, "getTokenAccountsByOwner", params)
	if err != nil {
		return "0", fmt.Errorf("failed to get Solana token accounts: %w", err)
	}

	// Parse response
	var response struct {
		Value []SolanaTokenAccount `json:"value"`
	}
	if err := json.Unmarshal(result, &response); err != nil {
		return "0", fmt.Errorf("failed to parse Solana response: %w", err)
	}

	// If no token accounts found, balance is 0
	if len(response.Value) == 0 {
		return "0", nil
	}

	// Sum up balances from all token accounts (user might have multiple)
	totalBalance := big.NewInt(0)
	for _, account := range response.Value {
		amount := account.Account.Data.Parsed.Info.TokenAmount.Amount
		if amount == "" {
			continue
		}

		balance := new(big.Int)
		balance.SetString(amount, 10)
		totalBalance.Add(totalBalance, balance)
	}

	return totalBalance.String(), nil
}

// GetTokenBalanceFormatted fetches and formats SPL token balance with decimals
func (s *SolanaClient) GetTokenBalanceFormatted(ctx context.Context, ownerAddress, mintAddress string, decimals int) (string, error) {
	balance, err := s.GetTokenBalance(ctx, ownerAddress, mintAddress)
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

// GetBalance gets native SOL balance
func (s *SolanaClient) GetBalance(ctx context.Context, address string) (uint64, error) {
	params := []interface{}{address}

	result, err := s.Call(ctx, "getBalance", params)
	if err != nil {
		return 0, fmt.Errorf("failed to get Solana balance: %w", err)
	}

	var response struct {
		Value uint64 `json:"value"`
	}
	if err := json.Unmarshal(result, &response); err != nil {
		return 0, fmt.Errorf("failed to parse balance: %w", err)
	}

	return response.Value, nil
}

// GetSlot gets the current slot
func (s *SolanaClient) GetSlot(ctx context.Context) (uint64, error) {
	result, err := s.Call(ctx, "getSlot", []interface{}{})
	if err != nil {
		return 0, fmt.Errorf("failed to get slot: %w", err)
	}

	var slot uint64
	if err := json.Unmarshal(result, &slot); err != nil {
		return 0, fmt.Errorf("failed to parse slot: %w", err)
	}

	return slot, nil
}
