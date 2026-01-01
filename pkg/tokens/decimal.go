package tokens

// Token decimal
const (
	USDC_DECIMALS = 6
	USDT_DECIMALS = 6
	USDS_DECIMALS = 18
)

// Token names
const (
	USDC = "usdc"
	USDT = "usdt"
	USDS = "usds"
)

// GetDecimals gets token default decimal
func GetDecimals(tokenName string) int {
	switch tokenName {
	case USDC:
		return USDC_DECIMALS
	case USDT:
		return USDT_DECIMALS
	case USDS:
		return USDS_DECIMALS
	default:
		return 6
	}
}
