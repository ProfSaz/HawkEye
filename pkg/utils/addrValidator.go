package utils

// AddressType represents the type of blockchain address
type AddressType int

const (
	AddressTypeUnknown AddressType = iota
	AddressTypeEVM     // Ethereum, Polygon, Base
	AddressTypeAptos
	AddressTypeSolana
)

// DetectAddressType determines which blockchain(s) an address belongs to
func DetectAddressType(address string) AddressType {
	// Check EVM first (most common)
	if IsValidEVMAddress(address) {
		return AddressTypeEVM
	}

	// Check Solana (must check before Aptos since Aptos regex is broader)
	if IsValidSolanaAddress(address) {
		return AddressTypeSolana
	}

	// Check Aptos
	if IsValidAptosAddress(address) {
		return AddressTypeAptos
	}

	return AddressTypeUnknown
}

// GetCompatibleChains returns chains compatible with the address type
func GetCompatibleChains(addressType AddressType) []string {
	switch addressType {
	case AddressTypeEVM:
		return []string{"ethereum", "polygon", "base"}
	case AddressTypeAptos:
		return []string{"aptos"}
	case AddressTypeSolana:
		return []string{"solana"}
	default:
		return []string{}
	}
}

// IsChainCompatible checks if an address type is compatible with a chain
func IsChainCompatible(addressType AddressType, chain string) bool {
	compatibleChains := GetCompatibleChains(addressType)
	for _, c := range compatibleChains {
		if c == chain {
			return true
		}
	}
	return false
}