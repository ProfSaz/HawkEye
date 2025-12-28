package cache

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Common errors
var (
	ErrCacheMiss = errors.New("cache miss")
)

// Cache defines the interface for cache operations
type Cache interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key, value string) error
	SetWithTTL(ctx context.Context, key, value string, ttl time.Duration) error
	MGet(ctx context.Context, keys []string) (map[string]string, error)
	MSet(ctx context.Context, pairs map[string]string) error
	Delete(ctx context.Context, keys ...string) error
	Exists(ctx context.Context, key string) (bool, error)
	Ping(ctx context.Context) error
	Close() error
}

// GenerateBalanceKey creates a cache key for a balance
func GenerateBalanceKey(chain, address, token string) string {
	return fmt.Sprintf("balance:%s:%s:%s", chain, address, token)
}

// GenerateAddressKey creates a cache key for all balances of an address
func GenerateAddressKey(address string) string {
	return fmt.Sprintf("address:%s", address)
}

// ParseBalanceKey extracts chain, address, and token from a balance key
// Returns error if key format is invalid
func ParseBalanceKey(key string) (chain, address, token string, err error) {
	parts := strings.Split(key, ":")
	if len(parts) != 4 || parts[0] != "balance" {
		return "", "", "", fmt.Errorf("invalid balance key format: %s", key)
	}
	return parts[1], parts[2], parts[3], nil
}
