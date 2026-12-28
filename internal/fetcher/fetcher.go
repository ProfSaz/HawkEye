package fetcher

import (
	"context"
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/ProfSaz/HawkEye/internal/cache"
	"github.com/ProfSaz/HawkEye/internal/config"
	"github.com/ProfSaz/HawkEye/internal/fetcher/chains"
	"github.com/ProfSaz/HawkEye/internal/models"
	"github.com/ProfSaz/HawkEye/internal/rpc"
	"github.com/ProfSaz/HawkEye/pkg/utils"
)

// Service handles balance fetching operations
type Service struct {
	cache          cache.Cache
	rpcManager     *rpc.Manager
	chainFetchers  map[string]ChainFetcher
	workerPoolSize int
	queueSize      int
}

// NewService creates a new fetcher service
func NewService(
	cache cache.Cache,
	rpcManager *rpc.Manager,
	cfg *config.Config,
) *Service {
	service := &Service{
		cache:          cache,
		rpcManager:     rpcManager,
		chainFetchers:  make(map[string]ChainFetcher),
		workerPoolSize: cfg.WorkerPool.MaxWorkers,
		queueSize:      cfg.WorkerPool.QueueSize,
	}

	// Initialize chain fetchers
	if rpcManager.Ethereum != nil {
		service.chainFetchers["ethereum"] = chains.NewEthereumFetcher(
			rpcManager.Ethereum,
			cfg.Chains.Ethereum,
		)
	}

	if rpcManager.Polygon != nil {
		service.chainFetchers["polygon"] = chains.NewPolygonFetcher(
			rpcManager.Polygon,
			cfg.Chains.Polygon,
		)
	}

	if rpcManager.Base != nil {
		service.chainFetchers["base"] = chains.NewBaseFetcher(
			rpcManager.Base,
			cfg.Chains.Base,
		)
	}

	if rpcManager.Aptos != nil {
		service.chainFetchers["aptos"] = chains.NewAptosFetcher(
			rpcManager.Aptos,
			cfg.Chains.Aptos,
		)
	}

	if rpcManager.Solana != nil {
		service.chainFetchers["solana"] = chains.NewSolanaFetcher(
			rpcManager.Solana,
			cfg.Chains.Solana,
		)
	}

	return service
}

// FetchSingleAddress fetches balances for a single address across compatible chains
func (s *Service) FetchSingleAddress(ctx context.Context, address string) (*models.Balance, *models.ResponseMetadata, error) {
	startTime := time.Now()

	// Detect address type to determine which chains to query
	addressType := utils.DetectAddressType(address)
	if addressType == utils.AddressTypeUnknown {
		return nil, nil, fmt.Errorf("invalid or unsupported address format")
	}

	compatibleChains := utils.GetCompatibleChains(addressType)

	// Try to get from cache first
	cachedBalance, cacheHit := s.getFromCache(ctx, address)
	if cacheHit {
		metadata := &models.ResponseMetadata{
			CacheHit:       true,
			ResponseTimeMs: time.Since(startTime).Milliseconds(),
		}
		return cachedBalance, metadata, nil
	}

	balances := &models.ChainBalances{}
	var mu sync.Mutex
	var wg sync.WaitGroup

	for chainName, fetcher := range s.chainFetchers {
		if !utils.IsChainCompatible(addressType, chainName) {
			continue
		}

		wg.Add(1)
		go func(chain string, f ChainFetcher) {
			defer wg.Done()

			results, err := f.FetchBalances(ctx, address)
			if err != nil {
				return
			}

			tokenBalances := &models.TokenBalance{
				USDC: "0.00",
				USDT: "0.00",
				USDS: "0.00",
			}

			for _, result := range results {
				// Cache individual token balance
				cacheKey := cache.GenerateBalanceKey(result.Chain, result.Address, result.Token)
				if err := s.cache.Set(ctx, cacheKey, result.Balance); err != nil {
					fmt.Println("cache set failed:", err)
				}

				// Aggregate
				switch result.Token {
				case TokenUSDC:
					tokenBalances.USDC = result.Balance
				case TokenUSDT:
					tokenBalances.USDT = result.Balance
				case TokenUSDS:
					tokenBalances.USDS = result.Balance
				}
			}

			mu.Lock()
			switch chain {
			case "ethereum":
				balances.Ethereum = tokenBalances
			case "polygon":
				balances.Polygon = tokenBalances
			case "base":
				balances.Base = tokenBalances
			case "aptos":
				balances.Aptos = tokenBalances
			case "solana":
				balances.Solana = tokenBalances
			}
			mu.Unlock()
		}(chainName, fetcher)
	}

	wg.Wait()

	// Calculate total USD value (assuming 1:1 for stablecoins)
	totalUSD := s.calculateTotalUSD(balances)

	balance := &models.Balance{
		Address:   address,
		Timestamp: time.Now(),
		TotalUSD:  totalUSD,
		Chains:    balances,
	}

	metadata := &models.ResponseMetadata{
		CacheHit:         false,
		ResponseTimeMs:   time.Since(startTime).Milliseconds(),
		CompatibleChains: compatibleChains,
	}

	return balance, metadata, nil
}

// FetchBatchAddresses fetches balances for multiple addresses
func (s *Service) FetchBatchAddresses(ctx context.Context, addresses []string, options *models.RequestOptions) (*models.BatchBalanceResponse, error) {
	startTime := time.Now()

	// Detect address types for all addresses
	addressTypes := make(map[string]utils.AddressType)
	for _, addr := range addresses {
		addressTypes[addr] = utils.DetectAddressType(addr)
	}

	// Check cache for all addresses
	cacheKeys := s.generateCacheKeysForBatch(addresses, options, addressTypes)
	cachedData, err := s.cache.MGet(ctx, cacheKeys)
	if err != nil {
		cachedData = make(map[string]string)
	}

	cacheHits := len(cachedData)
	cacheMisses := len(cacheKeys) - cacheHits

	// Create worker pool
	pool := NewWorkerPool(s.workerPoolSize, s.queueSize)
	pool.Start(s.fetchJobHandler)

	// Submit jobs for cache misses
	for _, addr := range addresses {
		addressType := addressTypes[addr]
		if addressType == utils.AddressTypeUnknown {
			continue
		}

		for chainName := range s.chainFetchers {
			if !utils.IsChainCompatible(addressType, chainName) {
				continue
			}

			if options != nil && !s.shouldIncludeChain(chainName, options) {
				continue
			}

			tokens := []string{TokenUSDC, TokenUSDT, TokenUSDS}
			for _, token := range tokens {
				if options != nil && !s.shouldIncludeToken(token, options) {
					continue
				}

				cacheKey := cache.GenerateBalanceKey(chainName, addr, token)
				if _, found := cachedData[cacheKey]; !found {
					pool.Submit(FetchJob{
						Chain:   chainName,
						Address: addr,
						Token:   token,
					})
				}
			}
		}
	}

	results := make(map[string]map[string]map[string]string)

	// Drain results in a single consumer goroutine. pool.Close() closes the
	// results channel once all workers finish, so ranging terminates cleanly.
	// We join the consumer (consumerDone) before reading `results` to avoid a
	// data race with aggregateBatchResults below.
	consumerDone := make(chan struct{})
	go func() {
		defer close(consumerDone)
		for result := range pool.Results() {
			if _, ok := results[result.Job.Address]; !ok {
				results[result.Job.Address] = make(map[string]map[string]string)
			}
			if _, ok := results[result.Job.Address][result.Job.Chain]; !ok {
				results[result.Job.Address][result.Job.Chain] = make(map[string]string)
			}

			if result.Error == nil {
				results[result.Job.Address][result.Job.Chain][result.Job.Token] = result.Balance

				cacheKey := cache.GenerateBalanceKey(result.Job.Chain, result.Job.Address, result.Job.Token)
				if err := s.cache.Set(context.Background(), cacheKey, result.Balance); err != nil {
					fmt.Println("cache set failed:", err)
				}
			}
		}
	}()

	pool.Close()   // closes jobQueue, waits for workers, then closes results
	<-consumerDone // ensure the consumer has finished writing `results`

	batchResults := s.aggregateBatchResults(addresses, cachedData, results, options)

	totalUSD := 0.0
	successful := 0
	failed := 0
	for _, result := range batchResults {
		totalUSD += result.TotalUSD
		if result.Error == "" {
			successful++
		} else {
			failed++
		}
	}

	cacheHitRate := fmt.Sprintf("%.1f%%", float64(cacheHits)/float64(len(cacheKeys))*100)

	response := &models.BatchBalanceResponse{
		TotalAddresses: len(addresses),
		Successful:     successful,
		Failed:         failed,
		TotalValueUSD:  totalUSD,
		Results:        batchResults,
		Performance: &models.PerformanceMetrics{
			TotalTimeMs:  time.Since(startTime).Milliseconds(),
			CacheHitRate: cacheHitRate,
			RPCCalls:     cacheMisses,
			RedisHits:    cacheHits,
		},
	}

	return response, nil
}

func (s *Service) fetchJobHandler(ctx context.Context, job FetchJob) FetchResult {
	fetcher, ok := s.chainFetchers[job.Chain]
	if !ok {
		return FetchResult{
			Job:   job,
			Error: fmt.Errorf("chain not supported: %s", job.Chain),
		}
	}

	results, err := fetcher.FetchBalances(ctx, job.Address)
	if err != nil {
		return FetchResult{
			Job:   job,
			Error: err,
		}
	}

	for _, result := range results {
		if result.Token == job.Token {
			return FetchResult{
				Job:     job,
				Balance: result.Balance,
				Error:   result.Error,
			}
		}
	}

	return FetchResult{
		Job:     job,
		Balance: "0.00",
	}
}

func (s *Service) getFromCache(ctx context.Context, address string) (*models.Balance, bool) {
	addressType := utils.DetectAddressType(address)
	if addressType == utils.AddressTypeUnknown {
		return nil, false
	}

	compatibleChains := utils.GetCompatibleChains(addressType)

	// Generate cache keys
	cacheKeys := []string{}
	for _, chain := range compatibleChains {
		if _, exists := s.chainFetchers[chain]; !exists {
			continue
		}

		for _, token := range []string{TokenUSDC, TokenUSDT, TokenUSDS} {
			cacheKeys = append(cacheKeys, cache.GenerateBalanceKey(chain, address, token))
		}
	}

	if len(cacheKeys) == 0 {
		return nil, false
	}

	cachedData, err := s.cache.MGet(ctx, cacheKeys)
	if err != nil || len(cachedData) == 0 {
		return nil, false
	}

	if len(cachedData) < int(float64(len(cacheKeys))*0.8) {
		return nil, false
	}

	chainBalances := &models.ChainBalances{}

	for _, chain := range compatibleChains {
		tokenBalances := &models.TokenBalance{
			USDC: "0.00",
			USDT: "0.00",
			USDS: "0.00",
		}

		usdcKey := cache.GenerateBalanceKey(chain, address, TokenUSDC)
		usdtKey := cache.GenerateBalanceKey(chain, address, TokenUSDT)
		USDSKey := cache.GenerateBalanceKey(chain, address, TokenUSDS)

		if val, ok := cachedData[usdcKey]; ok {
			tokenBalances.USDC = val
		}
		if val, ok := cachedData[usdtKey]; ok {
			tokenBalances.USDT = val
		}
		if val, ok := cachedData[USDSKey]; ok {
			tokenBalances.USDS = val
		}

		// Assign to chain
		switch chain {
		case "ethereum":
			chainBalances.Ethereum = tokenBalances
		case "polygon":
			chainBalances.Polygon = tokenBalances
		case "base":
			chainBalances.Base = tokenBalances
		case "aptos":
			chainBalances.Aptos = tokenBalances
		case "solana":
			chainBalances.Solana = tokenBalances
		}
	}

	totalUSD := s.calculateTotalUSD(chainBalances)

	return &models.Balance{
		Address:   address,
		Timestamp: time.Now(),
		TotalUSD:  totalUSD,
		Chains:    chainBalances,
	}, true
}

func (s *Service) generateCacheKeysForBatch(addresses []string, options *models.RequestOptions, addressTypes map[string]utils.AddressType) []string {
	keys := []string{}

	for _, addr := range addresses {
		addressType := addressTypes[addr]
		if addressType == utils.AddressTypeUnknown {
			continue
		}

		for chainName := range s.chainFetchers {
			if !utils.IsChainCompatible(addressType, chainName) {
				continue
			}

			if options != nil && !s.shouldIncludeChain(chainName, options) {
				continue
			}

			tokens := []string{TokenUSDC, TokenUSDT, TokenUSDS}
			for _, token := range tokens {
				if options != nil && !s.shouldIncludeToken(token, options) {
					continue
				}

				keys = append(keys, cache.GenerateBalanceKey(chainName, addr, token))
			}
		}
	}

	return keys
}

func (s *Service) shouldIncludeChain(chain string, options *models.RequestOptions) bool {
	if options == nil || len(options.Chains) == 0 {
		return true
	}

	for _, c := range options.Chains {
		if c == chain {
			return true
		}
	}

	return false
}

func (s *Service) shouldIncludeToken(token string, options *models.RequestOptions) bool {
	if options == nil || len(options.Tokens) == 0 {
		return true
	}

	for _, t := range options.Tokens {
		if t == token {
			return true
		}
	}

	return false
}

//nolint:gocyclo
func (s *Service) aggregateBatchResults(
	addresses []string,
	cachedData map[string]string,
	fetchedData map[string]map[string]map[string]string,
	options *models.RequestOptions,
) []*models.BatchBalanceResult {
	results := make([]*models.BatchBalanceResult, 0, len(addresses))

	for _, addr := range addresses {
		chainBalances := &models.ChainBalances{}

		addressType := utils.DetectAddressType(addr)
		if addressType == utils.AddressTypeUnknown {
			continue
		}

		for chainName := range s.chainFetchers {
			if !utils.IsChainCompatible(addressType, chainName) {
				continue
			}

			if options != nil && !s.shouldIncludeChain(chainName, options) {
				continue
			}

			tokenBalances := &models.TokenBalance{}

			tokensToProcess := []string{TokenUSDC, TokenUSDT, TokenUSDS}
			if options != nil && len(options.Tokens) > 0 {
				tokensToProcess = options.Tokens
			}

			for _, token := range tokensToProcess {
				switch token {
				case TokenUSDC:
					tokenBalances.USDC = "0.00"
				case TokenUSDT:
					tokenBalances.USDT = "0.00"
				case TokenUSDS:
					tokenBalances.USDS = "0.00"
				}
			}

			for _, token := range tokensToProcess {
				cacheKey := cache.GenerateBalanceKey(chainName, addr, token)

				var balance string
				if val, ok := cachedData[cacheKey]; ok {
					balance = val
				} else if fetchedData[addr] != nil && fetchedData[addr][chainName] != nil {
					if val, ok := fetchedData[addr][chainName][token]; ok {
						balance = val
					}
				}

				if balance != "" {
					switch token {
					case TokenUSDC:
						tokenBalances.USDC = balance
					case TokenUSDT:
						tokenBalances.USDT = balance
					case TokenUSDS:
						tokenBalances.USDS = balance
					}
				}
			}

			switch chainName {
			case "ethereum":
				chainBalances.Ethereum = tokenBalances
			case "polygon":
				chainBalances.Polygon = tokenBalances
			case "base":
				chainBalances.Base = tokenBalances
			case "aptos":
				chainBalances.Aptos = tokenBalances
			case "solana":
				chainBalances.Solana = tokenBalances
			}
		}

		totalUSD := s.calculateTotalUSD(chainBalances)

		results = append(results, &models.BatchBalanceResult{
			Address:  addr,
			TotalUSD: totalUSD,
			Chains:   chainBalances,
		})
	}

	return results
}

func (s *Service) calculateTotalUSD(balances *models.ChainBalances) float64 {
	total := 0.0

	addBalance := func(balance string) {
		val, err := strconv.ParseFloat(balance, 64)
		if err == nil {
			total += val
		}
	}

	if balances.Ethereum != nil {
		addBalance(balances.Ethereum.USDC)
		addBalance(balances.Ethereum.USDT)
		addBalance(balances.Ethereum.USDS)
	}

	if balances.Polygon != nil {
		addBalance(balances.Polygon.USDC)
		addBalance(balances.Polygon.USDT)
		addBalance(balances.Polygon.USDS)
	}

	if balances.Base != nil {
		addBalance(balances.Base.USDC)
		addBalance(balances.Base.USDT)
		addBalance(balances.Base.USDS)
	}

	if balances.Aptos != nil {
		addBalance(balances.Aptos.USDC)
		addBalance(balances.Aptos.USDT)
	}

	if balances.Solana != nil {
		addBalance(balances.Solana.USDC)
		addBalance(balances.Solana.USDT)
	}

	return total
}

func (s *Service) FetchSingleAddressFiltered(ctx context.Context, address string, chains []string, tokens []string) (*models.Balance, *models.ResponseMetadata, error) {
	startTime := time.Now()

	// Detect address type to validate compatibility
	addressType := utils.DetectAddressType(address)
	if addressType == utils.AddressTypeUnknown {
		return nil, nil, fmt.Errorf("invalid or unsupported address format")
	}

	if len(chains) == 0 {
		chains = utils.GetCompatibleChains(addressType)
	} else {
		for _, chain := range chains {
			if !utils.IsChainCompatible(addressType, chain) {
				return nil, nil, fmt.Errorf("chain '%s' is not compatible with address type", chain)
			}
		}
	}

	if len(tokens) == 0 {
		tokens = []string{TokenUSDC, TokenUSDT, TokenUSDS}
	}

	cachedBalance, cacheHit := s.getFromCacheFiltered(ctx, address, chains, tokens)
	if cacheHit {
		metadata := &models.ResponseMetadata{
			CacheHit:         true,
			ResponseTimeMs:   time.Since(startTime).Milliseconds(),
			CompatibleChains: chains,
		}
		return cachedBalance, metadata, nil
	}

	balances := &models.ChainBalances{}
	var mu sync.Mutex
	var wg sync.WaitGroup

	for _, chainName := range chains {
		fetcher, exists := s.chainFetchers[chainName]
		if !exists {
			continue
		}

		wg.Add(1)
		go func(chain string, f ChainFetcher) {
			defer wg.Done()

			results, err := f.FetchBalances(ctx, address)
			if err != nil {
				return
			}

			tokenBalances := &models.TokenBalance{}

			for _, token := range tokens {
				switch token {
				case TokenUSDC:
					tokenBalances.USDC = "0.00"
				case TokenUSDT:
					tokenBalances.USDT = "0.00"
				case TokenUSDS:
					tokenBalances.USDS = "0.00"
				}
			}

			for _, result := range results {
				cacheKey := cache.GenerateBalanceKey(result.Chain, result.Address, result.Token)
				if err := s.cache.Set(ctx, cacheKey, result.Balance); err != nil {
					fmt.Println("cache set failed:", err)
				}

				if s.shouldIncludeTokenInResult(result.Token, tokens) {
					switch result.Token {
					case TokenUSDC:
						tokenBalances.USDC = result.Balance
					case TokenUSDT:
						tokenBalances.USDT = result.Balance
					case TokenUSDS:
						tokenBalances.USDS = result.Balance
					}
				}
			}

			mu.Lock()
			switch chain {
			case "ethereum":
				balances.Ethereum = tokenBalances
			case "polygon":
				balances.Polygon = tokenBalances
			case "base":
				balances.Base = tokenBalances
			case "aptos":
				balances.Aptos = tokenBalances
			case "solana":
				balances.Solana = tokenBalances
			}
			mu.Unlock()
		}(chainName, fetcher)
	}

	wg.Wait()

	totalUSD := s.calculateTotalUSD(balances)

	balance := &models.Balance{
		Address:   address,
		Timestamp: time.Now(),
		TotalUSD:  totalUSD,
		Chains:    balances,
	}

	metadata := &models.ResponseMetadata{
		CacheHit:         false,
		ResponseTimeMs:   time.Since(startTime).Milliseconds(),
		CompatibleChains: chains,
	}

	return balance, metadata, nil
}

// shouldIncludeTokenInResult checks if a token should be included in results
func (s *Service) shouldIncludeTokenInResult(token string, tokens []string) bool {
	if len(tokens) == 0 {
		return true
	}

	for _, t := range tokens {
		if t == token {
			return true
		}
	}
	return false
}

// getFromCacheFiltered retrieves cached data for specified chains and tokens only
func (s *Service) getFromCacheFiltered(ctx context.Context, address string, chains []string, tokens []string) (*models.Balance, bool) {
	cacheKeys := []string{}
	for _, chain := range chains {
		if _, exists := s.chainFetchers[chain]; !exists {
			continue
		}

		for _, token := range tokens {
			cacheKeys = append(cacheKeys, cache.GenerateBalanceKey(chain, address, token))
		}
	}

	if len(cacheKeys) == 0 {
		return nil, false
	}

	cachedData, err := s.cache.MGet(ctx, cacheKeys)
	if err != nil || len(cachedData) == 0 {
		return nil, false
	}

	if len(cachedData) < int(float64(len(cacheKeys))*0.8) {
		return nil, false
	}

	chainBalances := &models.ChainBalances{}

	for _, chain := range chains {
		tokenBalances := &models.TokenBalance{}

		for _, token := range tokens {
			switch token {
			case TokenUSDC:
				tokenBalances.USDC = "0.00"
			case TokenUSDT:
				tokenBalances.USDT = "0.00"
			case TokenUSDS:
				tokenBalances.USDS = "0.00"
			}
		}

		for _, token := range tokens {
			cacheKey := cache.GenerateBalanceKey(chain, address, token)
			if val, ok := cachedData[cacheKey]; ok {
				switch token {
				case TokenUSDC:
					tokenBalances.USDC = val
				case TokenUSDT:
					tokenBalances.USDT = val
				case TokenUSDS:
					tokenBalances.USDS = val
				}
			}
		}

		switch chain {
		case "ethereum":
			chainBalances.Ethereum = tokenBalances
		case "polygon":
			chainBalances.Polygon = tokenBalances
		case "base":
			chainBalances.Base = tokenBalances
		case "aptos":
			chainBalances.Aptos = tokenBalances
		case "solana":
			chainBalances.Solana = tokenBalances
		}
	}

	totalUSD := s.calculateTotalUSD(chainBalances)

	return &models.Balance{
		Address:   address,
		Timestamp: time.Now(),
		TotalUSD:  totalUSD,
		Chains:    chainBalances,
	}, true
}
