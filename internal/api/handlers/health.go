package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/profsaz/hawk-eye-aggregator/internal/cache"
	"github.com/profsaz/hawk-eye-aggregator/internal/models"
)

// HealthHandler handles health check requests
type HealthHandler struct {
	cache cache.Cache
}

// NewHealthHandler creates a new health handler
func NewHealthHandler(cache cache.Cache) *HealthHandler {
	return &HealthHandler{
		cache: cache,
	}
}

// Handle handles the health check request
func (h *HealthHandler) Handle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Check Redis connectivity
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	redisStatus := "connected"
	if err := h.cache.Ping(ctx); err != nil {
		redisStatus = "disconnected"
	}

	response := models.HealthResponse{
		Status:    "healthy",
		Redis:     redisStatus,
		Timestamp: time.Now(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
