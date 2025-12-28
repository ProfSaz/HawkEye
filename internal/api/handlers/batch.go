package handlers

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/profsaz/hawk-eye-aggregator/internal/config"
	"github.com/profsaz/hawk-eye-aggregator/internal/fetcher"
	"github.com/profsaz/hawk-eye-aggregator/internal/models"
)

// BatchHandler handles batch balance requests
type BatchHandler struct {
	fetcher *fetcher.Service
	config  *config.Config
}

// NewBatchHandler creates a new batch handler
func NewBatchHandler(fetcher *fetcher.Service, cfg *config.Config) *BatchHandler {
	return &BatchHandler{
		fetcher: fetcher,
		config:  cfg,
	}
}

// Handle handles the batch balance request
func (h *BatchHandler) Handle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse request body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		h.sendError(w, "Failed to read request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var request models.BatchBalanceRequest
	if err := json.Unmarshal(body, &request); err != nil {
		h.sendError(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Validate request
	if err := request.Validate(h.config.RateLimit.BatchMaxAddresses); err != nil {
		h.sendError(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Fetch balances
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	response, err := h.fetcher.FetchBatchAddresses(ctx, request.Addresses, request.Options)
	if err != nil {
		h.sendError(w, "Failed to fetch balances: "+err.Error(), http.StatusInternalServerError)
		return
	}

	h.sendJSON(w, response, http.StatusOK)
}

// sendJSON sends a JSON response
func (h *BatchHandler) sendJSON(w http.ResponseWriter, data interface{}, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

// sendError sends an error response
func (h *BatchHandler) sendError(w http.ResponseWriter, message string, statusCode int) {
	response := models.ErrorResponse{
		Error:   http.StatusText(statusCode),
		Message: message,
		Code:    statusCode,
	}
	h.sendJSON(w, response, statusCode)
}
