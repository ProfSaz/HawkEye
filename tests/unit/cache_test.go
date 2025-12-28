package unit

import (
	"testing"

	"github.com/profsaz/hawk-eye-aggregator/internal/cache"
)

func TestGenerateBalanceKey(t *testing.T) {
	tests := []struct {
		name     string
		chain    string
		address  string
		token    string
		expected string
	}{
		{
			name:     "ethereum usdc",
			chain:    "ethereum",
			address:  "0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb",
			token:    "usdc",
			expected: "balance:ethereum:0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb:usdc",
		},
		{
			name:     "polygon usdt",
			chain:    "polygon",
			address:  "0x123abc456def",
			token:    "usdt",
			expected: "balance:polygon:0x123abc456def:usdt",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := cache.GenerateBalanceKey(tt.chain, tt.address, tt.token)
			if result != tt.expected {
				t.Errorf("GenerateBalanceKey() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestParseBalanceKey(t *testing.T) {
	tests := []struct {
		name          string
		key           string
		expectedChain string
		expectedAddr  string
		expectedToken string
		shouldError   bool
	}{
		{
			name:          "valid key",
			key:           "balance:ethereum:0x742d35:usdc",
			expectedChain: "ethereum",
			expectedAddr:  "0x742d35",
			expectedToken: "usdc",
			shouldError:   false,
		},
		{
			name:        "invalid key format",
			key:         "invalid:key",
			shouldError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chain, addr, token, err := cache.ParseBalanceKey(tt.key)

			if tt.shouldError {
				if err == nil {
					t.Error("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			if chain != tt.expectedChain {
				t.Errorf("chain = %v, want %v", chain, tt.expectedChain)
			}
			if addr != tt.expectedAddr {
				t.Errorf("addr = %v, want %v", addr, tt.expectedAddr)
			}
			if token != tt.expectedToken {
				t.Errorf("token = %v, want %v", token, tt.expectedToken)
			}
		})
	}
}
