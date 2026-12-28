package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/ProfSaz/HawkEye/internal/config"
	"github.com/ProfSaz/HawkEye/internal/fetcher"
	"github.com/ProfSaz/HawkEye/internal/models"
	"github.com/ProfSaz/HawkEye/pkg/utils"
)

// BalanceHandler handles single address balance requests
type BalanceHandler struct {
	fetcher *fetcher.Service
	config  *config.Config
}

// NewBalanceHandler creates a new balance handler
func NewBalanceHandler(fetcher *fetcher.Service, cfg *config.Config) *BalanceHandler {
	return &BalanceHandler{
		fetcher: fetcher,
		config:  cfg,
	}
}

// Handle handles the balance request
func (h *BalanceHandler) Handle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	// Expected format: /api/v1/balance/{address}
	path := strings.TrimPrefix(r.URL.Path, "/api/v1/balance/")
	address := strings.TrimSpace(path)

	if address == "" {
		h.sendError(w, "Address is required", http.StatusBadRequest)
		return
	}

	// Parse query parameters for chain filtering
	chainFilter := r.URL.Query().Get("chain")
	chains := []string{}
	if chainFilter != "" {
		chains = strings.Split(chainFilter, ",")
		for i, chain := range chains {
			chains[i] = strings.ToLower(strings.TrimSpace(chain))
		}
	}

	tokenFilter := r.URL.Query().Get("token")
	tokens := []string{}
	if tokenFilter != "" {
		tokens = strings.Split(tokenFilter, ",")
		for i, token := range tokens {
			tokens[i] = strings.ToLower(strings.TrimSpace(token))
		}
		if err := h.validateTokens(tokens); err != nil {
			h.sendError(w, err.Error(), http.StatusBadRequest)
			return
		}
	}

	// Validate address format
	if !h.isValidAddress(address) {
		h.sendError(w, "Invalid address format", http.StatusBadRequest)
		return
	}

	// Detect address type
	addressType := utils.DetectAddressType(address)
	if addressType == utils.AddressTypeUnknown {
		h.sendError(w, "Invalid or unsupported address format", http.StatusBadRequest)
		return
	}

	// Validate that requested chains are compatible with address type
	if len(chains) > 0 {
		if err := h.validateChainCompatibility(chains, addressType); err != nil {
			h.sendError(w, err.Error(), http.StatusBadRequest)
			return
		}
	}

	// Fetch balances with optional chain filtering
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	var balance *models.Balance
	var metadata *models.ResponseMetadata
	var err error

	if len(chains) > 0 || len(tokens) > 0 {
		balance, metadata, err = h.fetcher.FetchSingleAddressFiltered(ctx, address, chains, tokens)
	} else {
		balance, metadata, err = h.fetcher.FetchSingleAddress(ctx, address)
	}

	if errors.Is(err, fetcher.ErrAllFailed) {
		h.sendError(w, err.Error(), http.StatusBadGateway)
		return
	}
	if err != nil {
		h.sendError(w, "Failed to fetch balance: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Build response
	response := models.SingleBalanceResponse{
		Address:   balance.Address,
		Timestamp: balance.Timestamp,
		TotalUSD:  balance.TotalUSD,
		Chains:    balance.Chains,
		Errors:    balance.Errors,
		Metadata:  metadata,
	}

	h.sendJSON(w, response, http.StatusOK)
}

// isValidAddress performs basic address validation
func (h *BalanceHandler) isValidAddress(address string) bool {
	// Check if it could be an EVM address
	if utils.IsValidEVMAddress(address) {
		return true
	}

	// Check if it could be an Aptos address
	if utils.IsValidAptosAddress(address) {
		return true
	}

	// Check if it could be a Solana address
	if utils.IsValidSolanaAddress(address) {
		return true
	}

	return false
}

// validateChainCompatibility checks if requested chains are compatible with address type
func (h *BalanceHandler) validateChainCompatibility(chains []string, addressType utils.AddressType) error {
	validChains := []string{"ethereum", "polygon", "base", "aptos", "solana"}

	for _, chain := range chains {
		isValid := false
		for _, valid := range validChains {
			if chain == valid {
				isValid = true
				break
			}
		}

		if !isValid {
			return &models.InvalidChainError{Chain: chain}
		}

		if !utils.IsChainCompatible(addressType, chain) {
			compatibleChains := utils.GetCompatibleChains(addressType)
			return &models.IncompatibleChainError{
				Chain:            chain,
				AddressType:      string(addressType),
				CompatibleChains: compatibleChains,
			}
		}
	}

	return nil
}

// validateTokens checks if requested tokens are valid
func (h *BalanceHandler) validateTokens(tokens []string) error {
	validTokens := []string{"usdc", "usdt", "usds"}

	for _, token := range tokens {
		isValid := false
		for _, valid := range validTokens {
			if token == valid {
				isValid = true
				break
			}
		}

		if !isValid {
			return &models.InvalidTokenError{Token: token}
		}
	}

	return nil
}

// sendJSON sends a JSON response
func (h *BalanceHandler) sendJSON(w http.ResponseWriter, data interface{}, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

// sendError sends an error response
func (h *BalanceHandler) sendError(w http.ResponseWriter, message string, statusCode int) {
	response := models.ErrorResponse{
		Error:   http.StatusText(statusCode),
		Message: message,
		Code:    statusCode,
	}
	h.sendJSON(w, response, statusCode)
}
