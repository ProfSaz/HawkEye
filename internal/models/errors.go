package models

import (
	"errors"
	"fmt"
	"strings"
)

// Common errors
var (
	ErrNoAddresses      = errors.New("no addresses provided")
	ErrTooManyAddresses = errors.New("too many addresses provided")
	ErrInvalidAddress   = errors.New("invalid address format")
	ErrCacheError       = errors.New("cache operation failed")
	ErrRPCError         = errors.New("rpc call failed")
)

// InvalidChainError represents an error for an invalid chain name
type InvalidChainError struct {
	Chain string
}

// InvalidTokenError represents an error for an invalid token name
type InvalidTokenError struct {
	Token string
}

func (e *InvalidTokenError) Error() string {
	return fmt.Sprintf("invalid token: '%s'. Valid tokens are: usdc, usdt, usds", e.Token)
}
func (e *InvalidChainError) Error() string {
	return fmt.Sprintf("invalid chain: '%s'. Valid chains are: ethereum, polygon, base, aptos, solana", e.Chain)
}

// IncompatibleChainError represents an error when a chain is incompatible with an address type
type IncompatibleChainError struct {
	Chain            string
	AddressType      string
	CompatibleChains []string
}

func (e *IncompatibleChainError) Error() string {
	return fmt.Sprintf(
		"chain '%s' is not compatible with %s address. Compatible chains: %s",
		e.Chain,
		e.AddressType,
		strings.Join(e.CompatibleChains, ", "),
	)
}
