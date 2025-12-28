package utils

import (
	"regexp"
	"strings"
)

var (
	// EVM address format (Ethereum, Polygon, Base)
	evmAddressRegex = regexp.MustCompile(`^0x[0-9a-fA-F]{40}$`)

	// Aptos address format
	aptosAddressRegex = regexp.MustCompile(`^0x[0-9a-fA-F]{1,64}$`)

	// Solana address format (base58, 32-44 characters)
	solanaAddressRegex = regexp.MustCompile(`^[1-9A-HJ-NP-Za-km-z]{32,44}$`)
)

// IsValidEVMAddress checks if an address is a valid EVM address
func IsValidEVMAddress(address string) bool {
	return evmAddressRegex.MatchString(address)
}

// IsValidAptosAddress checks if an address is a valid Aptos address
func IsValidAptosAddress(address string) bool {
	return aptosAddressRegex.MatchString(address)
}

// IsValidSolanaAddress checks if an address is a valid Solana address
func IsValidSolanaAddress(address string) bool {
	return solanaAddressRegex.MatchString(address)
}

// NormalizeEVMAddress normalizes an EVM address to lowercase with 0x prefix
func NormalizeEVMAddress(address string) string {
	address = strings.TrimSpace(address)
	if !strings.HasPrefix(address, "0x") {
		address = "0x" + address
	}
	return strings.ToLower(address)
}

// NormalizeAptosAddress normalizes an Aptos address
func NormalizeAptosAddress(address string) string {
	address = strings.TrimSpace(address)
	if !strings.HasPrefix(address, "0x") {
		address = "0x" + address
	}
	return strings.ToLower(address)
}

// NormalizeSolanaAddress normalizes a Solana address (trim whitespace)
func NormalizeSolanaAddress(address string) string {
	return strings.TrimSpace(address)
}

// ValidateAddressForChain validates and normalizes an address for a specific chain
func ValidateAddressForChain(address, chain string) (string, bool) {
	switch strings.ToLower(chain) {
	case "ethereum", "polygon", "base":
		normalized := NormalizeEVMAddress(address)
		return normalized, IsValidEVMAddress(normalized)

	case "aptos":
		normalized := NormalizeAptosAddress(address)
		return normalized, IsValidAptosAddress(normalized)

	case "solana":
		normalized := NormalizeSolanaAddress(address)
		return normalized, IsValidSolanaAddress(normalized)

	default:
		return address, false
	}
}
