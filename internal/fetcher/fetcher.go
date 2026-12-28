package fetcher

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strconv"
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

// ErrAllFailed is returned when not one balance could be fetched
var ErrAllFailed = errors.New("no balances could be fetched, try again later")

var allTokens = []string{TokenUSDC, TokenUSDT, TokenUSDS}

// lookup is the balances found for a set of addresses, by cache key. A key that
// was asked for and is not in balances could not be fetched.
type lookup struct {
	balances  map[string]string
	asked     int
	cacheHits int
	rpcCalls  int
}

// FetchSingleAddress fetches balances for one address on every compatible chain
func (s *Service) FetchSingleAddress(ctx context.Context, address string) (*models.Balance, *models.ResponseMetadata, error) {
	return s.FetchSingleAddressFiltered(ctx, address, nil, nil)
}

// FetchSingleAddressFiltered fetches balances for one address, limited to the
// given chains and tokens. Empty means all of them.
func (s *Service) FetchSingleAddressFiltered(ctx context.Context, address string, chains []string, tokens []string) (*models.Balance, *models.ResponseMetadata, error) {
	startTime := time.Now()

	addressType := utils.DetectAddressType(address)
	if addressType == utils.AddressTypeUnknown {
		return nil, nil, fmt.Errorf("invalid or unsupported address format")
	}
	for _, chain := range chains {
		if !utils.IsChainCompatible(addressType, chain) {
			return nil, nil, fmt.Errorf("chain '%s' is not compatible with address type", chain)
		}
	}

	options := &models.RequestOptions{Chains: chains, Tokens: tokens}
	found := s.lookup(ctx, []string{address}, options)
	balances, totalUSD, failures := s.collect(address, options, found)
	if len(found.balances) == 0 {
		return nil, nil, ErrAllFailed
	}

	if len(chains) == 0 {
		chains = utils.GetCompatibleChains(addressType)
	}
	return &models.Balance{
			Address:   address,
			Timestamp: time.Now(),
			TotalUSD:  totalUSD,
			Chains:    balances,
			Errors:    failures,
		}, &models.ResponseMetadata{
			CacheHit:         found.cacheHits == found.asked,
			ResponseTimeMs:   time.Since(startTime).Milliseconds(),
			CompatibleChains: chains,
		}, nil
}

// FetchBatchAddresses fetches balances for multiple addresses
func (s *Service) FetchBatchAddresses(ctx context.Context, addresses []string, options *models.RequestOptions) (*models.BatchBalanceResponse, error) {
	startTime := time.Now()
	if options == nil {
		options = &models.RequestOptions{}
	}

	found := s.lookup(ctx, addresses, options)

	response := &models.BatchBalanceResponse{
		TotalAddresses: len(addresses),
		Results:        make([]*models.BatchBalanceResult, 0, len(addresses)),
	}
	for _, address := range addresses {
		balances, totalUSD, failures := s.collect(address, options, found)
		result := &models.BatchBalanceResult{
			Address:  address,
			TotalUSD: totalUSD,
			Chains:   balances,
			Errors:   failures,
		}
		switch {
		case utils.DetectAddressType(address) == utils.AddressTypeUnknown:
			result.Error = "invalid or unsupported address format"
		case len(failures) > 0:
			result.Error = "some balances could not be fetched, so the total is incomplete"
		case len(s.chainsFor(address, options)) == 0:
			result.Error = "none of the requested chains support this address"
		}

		if result.Error == "" {
			response.Successful++
		} else {
			response.Failed++
		}
		response.TotalValueUSD += totalUSD
		response.Results = append(response.Results, result)
	}

	hitRate := 0.0
	if found.asked > 0 {
		hitRate = float64(found.cacheHits) / float64(found.asked) * 100
	}
	response.Performance = &models.PerformanceMetrics{
		TotalTimeMs:  time.Since(startTime).Milliseconds(),
		CacheHitRate: fmt.Sprintf("%.1f%%", hitRate),
		RPCCalls:     found.rpcCalls,
		RedisHits:    found.cacheHits,
	}
	return response, nil
}

// chainsFor lists the chains to query for an address. It includes chains that
// this server has no RPC for only when they were asked for by name, or when
// there is nothing else, so that they are reported instead of left out quietly.
func (s *Service) chainsFor(address string, options *models.RequestOptions) []string {
	var enabled, disabled []string
	for _, chain := range utils.GetCompatibleChains(utils.DetectAddressType(address)) {
		if !includes(options.Chains, chain) {
			continue
		}
		if _, ok := s.chainFetchers[chain]; ok {
			enabled = append(enabled, chain)
		} else {
			disabled = append(disabled, chain)
		}
	}
	if len(options.Chains) > 0 || len(enabled) == 0 {
		return append(enabled, disabled...)
	}
	return enabled
}

// lookup reads every balance from the cache and fetches the ones missing,
// with one job per address and chain.
func (s *Service) lookup(ctx context.Context, addresses []string, options *models.RequestOptions) *lookup {
	var keys []string
	var targets []FetchJob
	seen := make(map[FetchJob]bool)
	for _, address := range addresses {
		for _, chain := range s.chainsFor(address, options) {
			job := FetchJob{Chain: chain, Address: address}
			if seen[job] {
				continue
			}
			seen[job] = true
			targets = append(targets, job)
			for _, token := range allTokens {
				if includes(options.Tokens, token) {
					keys = append(keys, cache.GenerateBalanceKey(chain, address, token))
				}
			}
		}
	}

	found := &lookup{asked: len(keys)}
	cached, err := s.cache.MGet(ctx, keys)
	if err != nil {
		log.Printf("cache read failed, fetching instead: %v", err)
		cached = make(map[string]string)
	}
	found.balances = cached
	found.cacheHits = len(cached)

	var jobs []FetchJob
	for _, job := range targets {
		if _, ok := s.chainFetchers[job.Chain]; !ok {
			continue
		}
		for _, token := range allTokens {
			if !includes(options.Tokens, token) {
				continue
			}
			if _, ok := cached[cache.GenerateBalanceKey(job.Chain, job.Address, token)]; !ok {
				jobs = append(jobs, job)
				break
			}
		}
	}
	if len(jobs) == 0 {
		return found
	}

	pool := NewWorkerPool(max(1, min(s.workerPoolSize, len(jobs))), max(0, s.queueSize))
	pool.Start(func(_ context.Context, job FetchJob) FetchResult {
		balances, err := s.chainFetchers[job.Chain].FetchBalances(ctx, job.Address)
		return FetchResult{Job: job, Balances: balances, Error: err}
	})
	// Submit from another goroutine: both queues are limited, so results have
	// to be read while jobs are still going in, or a large batch would hang.
	go func() {
		for _, job := range jobs {
			pool.Submit(job)
		}
		pool.Close()
	}()

	fresh := make(map[string]string)
	failed := 0
	var firstErr error
	fail := func(err error) {
		failed++
		if firstErr == nil {
			firstErr = err
		}
	}
	for result := range pool.Results() {
		if result.Error != nil {
			fail(result.Error)
			continue
		}
		// A token the chain does not have is a real zero
		balances := map[string]string{TokenUSDC: "0.00", TokenUSDT: "0.00", TokenUSDS: "0.00"}
		found.rpcCalls += len(result.Balances)
		for _, balance := range result.Balances {
			if balance.Error != nil {
				delete(balances, balance.Token)
				fail(balance.Error)
				continue
			}
			balances[balance.Token] = balance.Balance
		}
		for token, balance := range balances {
			fresh[cache.GenerateBalanceKey(result.Job.Chain, result.Job.Address, token)] = balance
		}
	}
	if failed > 0 {
		log.Printf("%d balance lookups failed, first error: %v", failed, firstErr)
	}

	if err := s.cache.MSet(context.WithoutCancel(ctx), fresh); err != nil {
		log.Printf("cache write failed: %v", err)
	}
	for key, balance := range fresh {
		found.balances[key] = balance
	}
	return found
}

// collect builds the response for one address from what was found
func (s *Service) collect(address string, options *models.RequestOptions, found *lookup) (*models.ChainBalances, float64, []models.BalanceError) {
	balances := &models.ChainBalances{}
	total := 0.0
	var failures []models.BalanceError

	for _, chain := range s.chainsFor(address, options) {
		if _, ok := s.chainFetchers[chain]; !ok {
			failures = append(failures, models.BalanceError{Chain: chain, Message: "chain is not enabled on this server"})
			continue
		}

		tokens := &models.TokenBalance{}
		for _, token := range allTokens {
			if !includes(options.Tokens, token) {
				continue
			}
			balance, ok := found.balances[cache.GenerateBalanceKey(chain, address, token)]
			if !ok {
				failures = append(failures, models.BalanceError{Chain: chain, Token: token, Message: "balance could not be fetched"})
				continue
			}
			tokens.Set(token, balance)
			if value, err := strconv.ParseFloat(balance, 64); err == nil {
				total += value // stablecoins, so counted as 1 USD each
			}
		}
		balances.Set(chain, tokens)
	}
	return balances, total, failures
}

// includes reports whether value is in the list. An empty list means no filter.
func includes(list []string, value string) bool {
	if len(list) == 0 {
		return true
	}
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}
