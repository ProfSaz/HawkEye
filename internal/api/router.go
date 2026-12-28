package api

import (
	"net/http"

	"github.com/ProfSaz/HawkEye/internal/api/handlers"
	"github.com/ProfSaz/HawkEye/internal/api/middleware"
	"github.com/ProfSaz/HawkEye/internal/cache"
	"github.com/ProfSaz/HawkEye/internal/config"
	"github.com/ProfSaz/HawkEye/internal/fetcher"
)

// SetupRouter sets up the HTTP router with all routes and middleware
func SetupRouter(
	cfg *config.Config,
	fetcherService *fetcher.Service,
	cacheClient cache.Cache,
) http.Handler {
	mux := http.NewServeMux()

	// Create handlers
	healthHandler := handlers.NewHealthHandler(cacheClient)
	balanceHandler := handlers.NewBalanceHandler(fetcherService, cfg)
	batchHandler := handlers.NewBatchHandler(fetcherService, cfg)

	// Register routes
	mux.HandleFunc("/health", healthHandler.Handle)
	mux.HandleFunc("/api/v1/balance/", balanceHandler.Handle)
	mux.HandleFunc("/api/v1/balance/batch", batchHandler.Handle)
	mux.HandleFunc("/metrics", handlers.MetricsHandler)

	// Apply middleware
	handler := middleware.CORS(mux)
	handler = middleware.Logging(handler)
	handler = middleware.RateLimit(handler, cfg.RateLimit.RequestsPerMinute)

	return handler
}
