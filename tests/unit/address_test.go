package unit

import (
	"testing"

	"github.com/profsaz/hawk-eye-aggregator/pkg/utils"
)

func TestIsValidEVMAddress(t *testing.T) {
	tests := []struct {
		name     string
		address  string
		expected bool
	}{
		{
			name:     "valid ethereum address",
			address:  "0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb1",
			expected: true,
		},
		{
			name:     "valid lowercase address",
			address:  "0x742d35cc6634c0532925a3b844bc9e7595f0beb1",
			expected: true,
		},
		{
			name:     "invalid - no 0x prefix",
			address:  "742d35Cc6634C0532925a3b844Bc9e7595f0bEb1",
			expected: false,
		},
		{
			name:     "invalid - too short",
			address:  "0x742d35",
			expected: false,
		},
		{
			name:     "invalid - too long",
			address:  "0x742d35Cc6634C0532925a3b844Bc9e7595f0bEbABC",
			expected: false,
		},
		{
			name:     "invalid - non-hex characters",
			address:  "0x742d35Gc6634C0532925a3b844Bc9e7595f0bEb1",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := utils.IsValidEVMAddress(tt.address)
			if result != tt.expected {
				t.Errorf("IsValidEVMAddress(%s) = %v, want %v", tt.address, result, tt.expected)
			}
		})
	}
}

func TestNormalizeEVMAddress(t *testing.T) {
	tests := []struct {
		name     string
		address  string
		expected string
	}{
		{
			name:     "uppercase to lowercase",
			address:  "0x742D35CC6634C0532925A3B844BC9E7595F0BEB",
			expected: "0x742d35cc6634c0532925a3b844bc9e7595f0beb",
		},
		{
			name:     "add 0x prefix",
			address:  "742d35Cc6634C0532925a3b844Bc9e7595f0bEb",
			expected: "0x742d35cc6634c0532925a3b844bc9e7595f0beb",
		},
		{
			name:     "trim whitespace",
			address:  "  0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb  ",
			expected: "0x742d35cc6634c0532925a3b844bc9e7595f0beb",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := utils.NormalizeEVMAddress(tt.address)
			if result != tt.expected {
				t.Errorf("NormalizeEVMAddress(%s) = %v, want %v", tt.address, result, tt.expected)
			}
		})
	}
}

func TestValidateAddressForChain(t *testing.T) {
	tests := []struct {
		name         string
		address      string
		chain        string
		expectedAddr string
		expectedOk   bool
	}{
		{
			name:         "valid ethereum address",
			address:      "0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb",
			chain:        "ethereum",
			expectedAddr: "0x742d35cc6634c0532925a3b844bc9e7595f0beb",
			expectedOk:   true,
		},
		{
			name:         "invalid ethereum address",
			address:      "invalid",
			chain:        "ethereum",
			expectedAddr: "0xinvalid",
			expectedOk:   false,
		},
		{
			name:       "unknown chain",
			address:    "0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb",
			chain:      "unknown",
			expectedOk: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			addr, ok := utils.ValidateAddressForChain(tt.address, tt.chain)
			if ok != tt.expectedOk {
				t.Errorf("ValidateAddressForChain() ok = %v, want %v", ok, tt.expectedOk)
			}
			if tt.expectedOk && addr != tt.expectedAddr {
				t.Errorf("ValidateAddressForChain() addr = %v, want %v", addr, tt.expectedAddr)
			}
		})
	}
}
