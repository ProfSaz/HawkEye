package main

import (
	"context"
	// "fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/profsaz/hawk-eye-aggregator/internal/api"
	"github.com/profsaz/hawk-eye-aggregator/internal/cache"
	"github.com/profsaz/hawk-eye-aggregator/internal/config"
	"github.com/profsaz/hawk-eye-aggregator/internal/fetcher"
	"github.com/profsaz/hawk-eye-aggregator/internal/rpc"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	log.Printf("Starting Stablecoin Balance Aggregator...")
	log.Printf("Environment: %s", cfg.Server.Env)
	log.Printf("Port: %s", cfg.Server.Port)

	// Initialize Redis cache
	log.Printf("Connecting to Redis at %s:%s...", cfg.Redis.Host, cfg.Redis.Port)
	redisClient, err := cache.NewRedisClient(
		cfg.Redis.Host,
		cfg.Redis.Port,
		cfg.Redis.Password,
		cfg.Redis.DB,
		cfg.Redis.PoolSize,
		cfg.Redis.CacheTTL,
	)
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	defer redisClient.Close()
	log.Printf("✓ Redis connected successfully")

	// Initialize RPC clients
	log.Printf("Initializing RPC clients...")
	rpcManager, err := rpc.NewManager(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize RPC manager: %v", err)
	}

	enabledChains := rpcManager.GetEnabledChains()
	log.Printf("✓ Enabled chains: %v", enabledChains)

	// Initialize fetcher service
	log.Printf("Initializing balance fetcher service...")
	fetcherService := fetcher.NewService(redisClient, rpcManager, cfg)
	log.Printf("✓ Fetcher service initialized")

	// Setup HTTP router
	log.Printf("Setting up HTTP router...")
	router := api.SetupRouter(cfg, fetcherService, redisClient)

	// Create HTTP server
	server := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("🚀 Server starting on http://localhost:%s", cfg.Server.Port)
		log.Printf("   Health check: http://localhost:%s/health", cfg.Server.Port)
		log.Printf("   Metrics: http://localhost:%s/metrics", cfg.Server.Port)
		log.Printf("   API: http://localhost:%s/api/v1/balance/{address}", cfg.Server.Port)

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Wait for interrupt signal for graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}

	log.Println("Server stopped")
}
