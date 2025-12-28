package unit

import (
	// "context"
	"testing"
	"time"

	"github.com/profsaz/hawk-eye-aggregator/internal/rpc"
)

func TestNewClient(t *testing.T) {
	client := rpc.NewClient("https://example.com", 10*time.Second, 3)

	if client == nil {
		t.Fatal("Expected client to be created")
	}
}

func TestJSONRPCRequest(t *testing.T) {
	// This tests the structure, not actual RPC calls
	req := rpc.JSONRPCRequest{
		JSONRPC: "2.0",
		Method:  "eth_blockNumber",
		Params:  []interface{}{},
		ID:      1,
	}

	if req.JSONRPC != "2.0" {
		t.Errorf("Expected JSONRPC version 2.0, got %s", req.JSONRPC)
	}

	if req.Method != "eth_blockNumber" {
		t.Errorf("Expected method eth_blockNumber, got %s", req.Method)
	}
}

func TestEVMClientCreation(t *testing.T) {
	client := rpc.NewEVMClient("ethereum", "https://eth.example.com", 10*time.Second, 3)

	if client == nil {
		t.Fatal("Expected EVM client to be created")
	}
}

func TestAptosClientCreation(t *testing.T) {
	client := rpc.NewAptosClient("https://aptos.example.com", 10*time.Second, 3)

	if client == nil {
		t.Fatal("Expected Aptos client to be created")
	}
}

func TestSolanaClientCreation(t *testing.T) {
	client := rpc.NewSolanaClient("https://solana.example.com", 10*time.Second, 3)

	if client == nil {
		t.Fatal("Expected Solana client to be created")
	}
}

// Note: Integration tests with real RPC endpoints should be in tests/integration/
// These are just unit tests for client creation and structure
