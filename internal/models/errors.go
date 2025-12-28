package models

import "errors"

// Common application errors
var (
	// Request validation errors
	ErrInvalidAddress   = errors.New("invalid address")
	ErrNoAddresses      = errors.New("no addresses provided")
	ErrTooManyAddresses = errors.New("too many addresses in batch request")
	ErrInvalidChain     = errors.New("invalid chain specified")
	ErrInvalidToken     = errors.New("invalid token specified")

	// RPC errors
	ErrRPCTimeout     = errors.New("RPC request timeout")
	ErrRPCFailed      = errors.New("RPC request failed")
	ErrRPCUnavailable = errors.New("RPC endpoint unavailable")

	// Cache errors
	ErrCacheUnavailable = errors.New("cache unavailable")

	// Internal errors
	ErrInternalServer     = errors.New("internal server error")
	ErrServiceUnavailable = errors.New("service unavailable")
)
