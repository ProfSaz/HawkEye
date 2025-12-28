package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/profsaz/hawk-eye-aggregator/internal/config"
	"github.com/profsaz/hawk-eye-aggregator/internal/fetcher"
	"github.com/profsaz/hawk-eye-aggregator/internal/models"
	"github.com/profsaz/hawk-eye-aggregator/pkg/utils"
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

	// Extract address from URL path
	// Expected format: /api/v1/balance/{address}
	path := strings.TrimPrefix(r.URL.Path, "/api/v1/balance/")
	address := strings.TrimSpace(path)

	if address == "" {
		h.sendError(w, "Address is required", http.StatusBadRequest)
		return
	}

	// Validate address format (basic validation)
	if !h.isValidAddress(address) {
		h.sendError(w, "Invalid address format", http.StatusBadRequest)
		return
	}

	// Fetch balances
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	balance, metadata, err := h.fetcher.FetchSingleAddress(ctx, address)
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
