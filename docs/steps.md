# 🎯 Build Steps - Stablecoin Balance Aggregator

Let's break down the entire build into clear, manageable steps. We'll go from foundation to full functionality.

---

## Phase 1: Project Foundation & Setup ⚙️

### Step 1: Initialize Project Structure
- [ ] Create directory structure
- [ ] Initialize Go module (`go mod init`)
- [ ] Create `.gitignore`
- [ ] Set up `.env.example` with all required variables
- [ ] Create basic `README.md`

### Step 2: Configuration Management
- [ ] Build `internal/config/config.go`
- [ ] Load environment variables
- [ ] Validate required configuration
- [ ] Set up defaults for optional config

### Step 3: Basic Project Files
- [ ] Create `Makefile` for common commands
- [ ] Set up `docker-compose.yml` (Redis + API service)
- [ ] Create `Dockerfile` (multi-stage build)
- [ ] Add `.golangci.yml` for linting

**Deliverable:** Empty project structure with configuration loaded ✅

---

## Phase 2: Cache Layer (Redis) 💾

### Step 4: Redis Client Setup
- [ ] Implement `internal/cache/redis.go`
- [ ] Create connection pool
- [ ] Add connection health checks
- [ ] Implement reconnection logic

### Step 5: Cache Interface & Operations
- [ ] Define cache interface in `internal/cache/cache.go`
- [ ] Implement `Get(key)` operation
- [ ] Implement `Set(key, value, ttl)` operation
- [ ] Implement `MGet(keys)` for batch operations
- [ ] Implement `Delete(key)` operation
- [ ] Add cache key generation utilities

### Step 6: Cache Testing
- [ ] Write unit tests for cache operations
- [ ] Test connection failures and recovery
- [ ] Benchmark cache performance

**Deliverable:** Fully functional Redis cache layer with tests ✅

---

## Phase 3: Data Models 📊

### Step 7: Core Models
- [ ] Create `internal/models/balance.go`
  - Balance struct
  - ChainBalance struct
  - TokenBalance struct
- [ ] Create `internal/models/request.go`
  - SingleBalanceRequest
  - BatchBalanceRequest
  - RequestOptions
- [ ] Create `internal/models/response.go`
  - SingleBalanceResponse
  - BatchBalanceResponse
  - PerformanceMetadata
  - ErrorResponse

### Step 8: Utilities
- [ ] Create `pkg/utils/address.go`
  - Address validation for each chain
  - Address normalization
- [ ] Create `pkg/utils/errors.go`
  - Custom error types
  - Error wrapping utilities

**Deliverable:** Complete type system for the application ✅

---

## Phase 4: RPC Client Layer 🌐

### Step 9: RPC Client Foundation
- [ ] Create `internal/rpc/client.go`
  - Connection pool manager
  - HTTP client with timeouts
  - Retry logic with exponential backoff
  - Rate limiting per RPC provider

### Step 10: EVM Chain RPC Clients
- [ ] Implement `internal/rpc/ethereum.go`
  - Connect to Ethereum RPC
  - Implement `eth_call` for ERC-20 balanceOf
  - Handle contract ABIs
  - Parse responses
- [ ] Test with real Ethereum RPC
- [ ] Clone for Polygon and Base (same EVM interface)

### Step 11: Aptos RPC Client
- [ ] Implement `internal/rpc/aptos.go`
  - Connect to Aptos REST API
  - Implement account resource queries
  - Parse Aptos-specific response formats
- [ ] Test with real Aptos RPC

### Step 12: Solana RPC Client
- [ ] Implement `internal/rpc/solana.go`
  - Connect to Solana RPC
  - Implement `getTokenAccountsByOwner`
  - Parse Solana token account structures
- [ ] Test with real Solana RPC

**Deliverable:** Working RPC clients for all 5 chains ✅

---

## Phase 5: Balance Fetcher Logic 🔍

### Step 13: Chain-Specific Fetchers
- [ ] Create `internal/fetcher/types.go` (interfaces and common types)
- [ ] Implement `internal/fetcher/chains/ethereum.go`
  - Fetch USDC balance
  - Fetch USDT balance
  - Fetch USDS balance
  - Return normalized BalanceResult
- [ ] Implement `internal/fetcher/chains/polygon.go`
- [ ] Implement `internal/fetcher/chains/base.go`
- [ ] Implement `internal/fetcher/chains/aptos.go`
- [ ] Implement `internal/fetcher/chains/solana.go`

### Step 14: Worker Pool for Concurrent Processing
- [ ] Implement `internal/fetcher/worker_pool.go`
  - Create worker pool with configurable size
  - Job queue with channels
  - Distribute work across workers
  - Collect results
  - Handle errors gracefully

### Step 15: Main Fetcher Orchestration
- [ ] Implement `internal/fetcher/fetcher.go`
  - **Single address flow:**
    - Check cache for all chains
    - Fetch missing data via RPC
    - Store in cache
    - Return aggregated result
  - **Batch address flow:**
    - Check cache for all addresses (MGet)
    - Queue cache misses to worker pool
    - Process concurrently
    - Store results in cache
    - Return aggregated results with performance metadata

### Step 16: Fetcher Testing
- [ ] Unit tests with mocked RPC clients
- [ ] Integration tests with real RPC (optional)
- [ ] Benchmark concurrent fetching

**Deliverable:** Core balance fetching engine complete ✅

---

## Phase 6: HTTP API Layer 🌍

### Step 17: Router Setup
- [ ] Create `internal/api/router.go`
  - Set up HTTP router (use `chi` or `gorilla/mux` or stdlib)
  - Register routes
  - Add middleware chain

### Step 18: Middleware
- [ ] Implement `internal/api/middleware/logging.go`
  - Request/response logging with `zerolog`
- [ ] Implement `internal/api/middleware/ratelimit.go`
  - Per-IP rate limiting
  - Configurable limits
- [ ] Implement `internal/api/middleware/cors.go`
  - CORS headers for browser access

### Step 19: API Handlers
- [ ] Implement `internal/api/handlers/health.go`
  - Health check endpoint
  - Redis connectivity check
- [ ] Implement `internal/api/handlers/balance.go`
  - `GET /api/v1/balance/{address}`
  - Validate address
  - Call fetcher service
  - Return JSON response
  - Handle errors
- [ ] Implement `internal/api/handlers/batch.go`
  - `POST /api/v1/balance/batch`
  - Validate request body
  - Enforce max address limit
  - Call batch fetcher
  - Return JSON with performance metadata

### Step 20: Main Server Entry Point
- [ ] Create `cmd/api/main.go`
  - Initialize config
  - Connect to Redis
  - Initialize RPC clients
  - Initialize fetcher service
  - Set up HTTP server
  - Graceful shutdown handling

**Deliverable:** Fully functional REST API ✅

---

## Phase 7: Observability & Monitoring 📈

### Step 21: Metrics Collection
- [ ] Implement `internal/metrics/prometheus.go`
  - Request counter
  - Response time histogram
  - Cache hit/miss counters
  - RPC call counters per chain
  - Worker queue size gauge
- [ ] Add `/metrics` endpoint

### Step 22: Structured Logging
- [ ] Set up `zerolog` throughout application
- [ ] Log key events:
  - API requests/responses
  - Cache hits/misses
  - RPC calls
  - Errors and retries
- [ ] Use structured JSON format

**Deliverable:** Full observability stack ✅

---

## Phase 8: Testing & Quality Assurance 🧪

### Step 23: Unit Tests
- [ ] Test cache layer (`tests/unit/cache_test.go`)
- [ ] Test fetcher logic (`tests/unit/fetcher_test.go`)
- [ ] Test utilities (address validation, errors)
- [ ] Aim for >80% coverage

### Step 24: Integration Tests
- [ ] Test full API flow (`tests/integration/api_test.go`)
- [ ] Test with real Redis instance
- [ ] Test with mocked RPC responses
- [ ] Test error scenarios (RPC down, Redis down)

### Step 25: Benchmark Tests
- [ ] Create `tests/benchmarks/balance_bench_test.go`
- [ ] Benchmark single address lookup
- [ ] Benchmark batch processing (1K, 10K, 100K addresses)
- [ ] Benchmark cache performance
- [ ] Document results

### Step 26: Load Testing
- [ ] Create `scripts/load_test.sh`
- [ ] Use `wrk` or `ab` for load testing
- [ ] Test at 100 req/s, 1000 req/s
- [ ] Identify bottlenecks
- [ ] Document results for article

**Deliverable:** Comprehensive test suite with performance data ✅

---

## Phase 9: Documentation 📚

### Step 27: API Documentation
- [ ] Create `docs/api.md` with all endpoints
- [ ] Add request/response examples
- [ ] Optional: Generate OpenAPI/Swagger spec

### Step 28: Architecture Documentation
- [ ] Create `docs/architecture.md`
- [ ] Add system architecture diagram
- [ ] Explain caching strategy
- [ ] Document worker pool design

### Step 29: Performance Documentation
- [ ] Create `docs/performance.md`
- [ ] Add benchmark results
- [ ] Show cache hit rate analysis
- [ ] Include load testing results
- [ ] Compare with/without Redis

### Step 30: README Enhancement
- [ ] Add architecture diagram
- [ ] Add performance charts
- [ ] Add getting started guide
- [ ] Add troubleshooting section

**Deliverable:** Complete documentation ✅

---

## Phase 10: Docker & Deployment 🐳

### Step 31: Docker Setup
- [ ] Create multi-stage `Dockerfile`
- [ ] Optimize image size
- [ ] Test local Docker build

### Step 32: Docker Compose
- [ ] Complete `docker-compose.yml`
  - Redis service
  - API service
  - Environment variables
  - Health checks
  - Volume mounts
- [ ] Test full stack with `docker-compose up`

### Step 33: Production Readiness
- [ ] Add health checks
- [ ] Configure graceful shutdown
- [ ] Set up log aggregation
- [ ] Add restart policies

**Deliverable:** Production-ready Docker setup ✅

---

## Phase 11: CI/CD & GitHub Polish 🚀

### Step 34: GitHub Actions
- [ ] Create `.github/workflows/ci.yml`
  - Run tests on push
  - Run linter
  - Build Docker image
- [ ] Create `.github/workflows/release.yml`
  - Tag releases
  - Push Docker images to registry

### Step 35: Repository Polish
- [ ] Add LICENSE (MIT)
- [ ] Add CONTRIBUTING.md
- [ ] Add issue templates
- [ ] Add pull request template
- [ ] Add GitHub badges to README

**Deliverable:** Professional GitHub repository ✅

---

## Phase 12: Article Writing ✍️

### Step 36: Write Technical Article
- [ ] Introduction & problem statement
- [ ] Architecture overview
- [ ] Deep dive into caching strategy
- [ ] Explain worker pool implementation
- [ ] Show benchmark results
- [ ] Lessons learned
- [ ] Code snippets with explanations
- [ ] Publish on Medium/Dev.to/Your blog

**Deliverable:** Published technical article ✅

---

## 📊 Summary Timeline

| Phase | Estimated Time | Complexity |
|-------|---------------|-----------|
| Phase 1: Foundation | 1-2 hours | Easy |
| Phase 2: Cache Layer | 2-3 hours | Medium |
| Phase 3: Data Models | 1 hour | Easy |
| Phase 4: RPC Clients | 4-6 hours | Hard |
| Phase 5: Fetcher Logic | 4-5 hours | Hard |
| Phase 6: HTTP API | 3-4 hours | Medium |
| Phase 7: Observability | 2-3 hours | Medium |
| Phase 8: Testing | 4-5 hours | Medium |
| Phase 9: Documentation | 2-3 hours | Easy |
| Phase 10: Docker | 2-3 hours | Medium |
| Phase 11: CI/CD | 2-3 hours | Medium |
| Phase 12: Article | 3-4 hours | Medium |
| **TOTAL** | **32-44 hours** | **Mixed** |

#### Initializer

mkdir -p cmd/api
mkdir -p internal/{api/{handlers,middleware},cache,config,fetcher/{chains},metrics,models,rpc}
mkdir -p pkg/utils
mkdir -p tests/{unit,integration,benchmarks}
mkdir -p scripts
mkdir -p deployments/docker
mkdir -p docs
mkdir -p .github/workflows

go mod init github.com/profsaz/hawk-eye-aggregator
