package models

import "time"

// TokenBalance represents balance for a single token
// TokenBalance represents token balances for a chain
type TokenBalance struct {
	USDC string `json:"usdc,omitempty"`
	USDT string `json:"usdt,omitempty"`
	USDS string `json:"usds,omitempty"`
}

// ChainBalances represents balances across all chains
type ChainBalances struct {
	Ethereum *TokenBalance `json:"ethereum,omitempty"`
	Polygon  *TokenBalance `json:"polygon,omitempty"`
	Base     *TokenBalance `json:"base,omitempty"`
	Aptos    *TokenBalance `json:"aptos,omitempty"`
	Solana   *TokenBalance `json:"solana,omitempty"`
}

// Balance represents a complete balance response for an address
type Balance struct {
	Address   string         `json:"address"`
	Timestamp time.Time      `json:"timestamp"`
	TotalUSD  float64        `json:"total_usd"`
	Chains    *ChainBalances `json:"chains"`
}

// BalanceResult represents the result of a balance fetch operation
type BalanceResult struct {
	Chain   string
	Address string
	Token   string
	Balance string
	Error   error
}

// BatchBalanceResult represents balance for a single address in batch
type BatchBalanceResult struct {
	Address  string         `json:"address"`
	TotalUSD float64        `json:"total_usd"`
	Chains   *ChainBalances `json:"chains"`
	Error    string         `json:"error,omitempty"`
}
