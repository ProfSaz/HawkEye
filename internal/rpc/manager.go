package rpc

import (
	"fmt"
	"github.com/profsaz/hawk-eye-aggregator/internal/config"
)

// Manager manages all RPC clients
type Manager struct {
	Ethereum *EVMClient
	Polygon  *EVMClient
	Base     *EVMClient
	Aptos    *AptosClient
	Solana   *SolanaClient
}

// NewManager creates a new RPC manager with all clients
func NewManager(cfg *config.Config) (*Manager, error) {
	timeout := cfg.RPC.Timeout
	maxRetries := cfg.RPC.MaxRetries

	manager := &Manager{}

	if cfg.Chains.Ethereum.RPCURL != "" {
		manager.Ethereum = NewEVMClient(
			"ethereum",
			cfg.Chains.Ethereum.RPCURL,
			timeout,
			maxRetries,
		)
	}

	// Initialize Polygon client if configured
	if cfg.Chains.Polygon.RPCURL != "" {
		manager.Polygon = NewEVMClient(
			"polygon",
			cfg.Chains.Polygon.RPCURL,
			timeout,
			maxRetries,
		)
	}

	// Initialize Base client if configured
	if cfg.Chains.Base.RPCURL != "" {
		manager.Base = NewEVMClient(
			"base",
			cfg.Chains.Base.RPCURL,
			timeout,
			maxRetries,
		)
	}

	// Initialize Aptos client if configured
	if cfg.Chains.Aptos.RPCURL != "" {
		manager.Aptos = NewAptosClient(
			cfg.Chains.Aptos.RPCURL,
			timeout,
			maxRetries,
		)
	}

	// Initialize Solana client if configured
	if cfg.Chains.Solana.RPCURL != "" {
		manager.Solana = NewSolanaClient(
			cfg.Chains.Solana.RPCURL,
			timeout,
			maxRetries,
		)
	}

	// Validate at least one client is configured
	if manager.Ethereum == nil && manager.Polygon == nil &&
		manager.Base == nil && manager.Aptos == nil && manager.Solana == nil {
		return nil, fmt.Errorf("no RPC clients configured")
	}

	return manager, nil
}

// IsChainEnabled checks if a chain is enabled
func (m *Manager) IsChainEnabled(chain string) bool {
	switch chain {
	case "ethereum":
		return m.Ethereum != nil
	case "polygon":
		return m.Polygon != nil
	case "base":
		return m.Base != nil
	case "aptos":
		return m.Aptos != nil
	case "solana":
		return m.Solana != nil
	default:
		return false
	}
}

// GetEnabledChains returns a list of enabled chains
func (m *Manager) GetEnabledChains() []string {
	chains := []string{}

	if m.Ethereum != nil {
		chains = append(chains, "ethereum")
	}
	if m.Polygon != nil {
		chains = append(chains, "polygon")
	}
	if m.Base != nil {
		chains = append(chains, "base")
	}
	if m.Aptos != nil {
		chains = append(chains, "aptos")
	}
	if m.Solana != nil {
		chains = append(chains, "solana")
	}

	return chains
}
