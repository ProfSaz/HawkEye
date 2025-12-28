package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/profsaz/hawk-eye-aggregator/internal/rpc"
)

func main() {
	// Test Aptos connection
	client := rpc.NewAptosClient(
		"https://fullnode.mainnet.aptoslabs.com/v1",
		10*time.Second,
		3,
	)

	// Test address (Aptos Foundation)
	address := "0x3b38735644d0be8ac37ebd84a1e42fa5c2487495ef8782f6c694b1a147f82426"

	// Test getting account info first
	ctx := context.Background()
	account, err := client.GetAccount(ctx, address)
	if err != nil {
		log.Fatalf("Failed to get account: %v", err)
	}

	fmt.Printf("Account info: %+v\n", account)

	// Test USDC balance with Layerzero bridged USDC
	usdcType := "0xf22bede237a07e121b56d91a491eb7bcdfd1f5907926a9e58338f964a01b17fa::asset::USDC"
	balance, err := client.GetCoinBalance(ctx, address, usdcType)
	if err != nil {
		log.Printf("USDC error: %v", err)
	} else {
		fmt.Printf("USDC Balance: %s\n", balance)
	}

	// Format with decimals
	formatted, err := client.GetCoinBalanceFormatted(ctx, address, usdcType, 6)
	if err != nil {
		log.Printf("Formatted error: %v", err)
	} else {
		fmt.Printf("USDC Formatted: %s\n", formatted)
	}
}