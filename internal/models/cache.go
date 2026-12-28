package models

import "time"

// TokenBalance represents balance for a single token
// TokenBalance represents token balances for a chain
type TokenBalance struct {
	USDC string `json:"usdc,omitempty"`
	USDT string `json:"usdt,omitempty"`
	USDS string `json:"usds,omitempty"`
}

// Set stores the balance of a token by name
func (t *TokenBalance) Set(token, balance string) {
	switch token {
	case "usdc":
		t.USDC = balance
	case "usdt":
		t.USDT = balance
	case "usds":
		t.USDS = balance
	}
}

// BalanceError says which balance is missing from a response. It is never
// reported as zero. Token is empty when the whole chain is missing.
type BalanceError struct {
	Chain   string `json:"chain"`
	Token   string `json:"token,omitempty"`
	Message string `json:"message"`
}

// ChainBalances represents balances across all chains
type ChainBalances struct {
	Ethereum *TokenBalance `json:"ethereum,omitempty"`
	Polygon  *TokenBalance `json:"polygon,omitempty"`
	Base     *TokenBalance `json:"base,omitempty"`
	Aptos    *TokenBalance `json:"aptos,omitempty"`
	Solana   *TokenBalance `json:"solana,omitempty"`
}

// Set stores the balances of a chain by name
func (c *ChainBalances) Set(chain string, balances *TokenBalance) {
	switch chain {
	case "ethereum":
		c.Ethereum = balances
	case "polygon":
		c.Polygon = balances
	case "base":
		c.Base = balances
	case "aptos":
		c.Aptos = balances
	case "solana":
		c.Solana = balances
	}
}

// Balance represents a complete balance response for an address
type Balance struct {
	Address   string         `json:"address"`
	Timestamp time.Time      `json:"timestamp"`
	TotalUSD  float64        `json:"total_usd"`
	Chains    *ChainBalances `json:"chains"`
	Errors    []BalanceError `json:"errors,omitempty"`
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
	Errors   []BalanceError `json:"errors,omitempty"`
}
