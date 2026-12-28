package unit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ProfSaz/HawkEye/internal/cache"
	"github.com/ProfSaz/HawkEye/internal/config"
	"github.com/ProfSaz/HawkEye/internal/fetcher"
	"github.com/ProfSaz/HawkEye/internal/models"
	"github.com/ProfSaz/HawkEye/internal/rpc"
)

const (
	usdc = "0x00000000000000000000000000000000000000c1"
	usdt = "0x00000000000000000000000000000000000000d1"
	usds = "0x00000000000000000000000000000000000000e1"
	addr = "0x1c7D4B196Cb0C7B01d743Fbc6116a902379C7238"
)

// memoryCache is a cache.Cache that lives in memory
type memoryCache struct {
	mu   sync.Mutex
	data map[string]string
}

func (m *memoryCache) MGet(_ context.Context, keys []string) (map[string]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	found := make(map[string]string)
	for _, key := range keys {
		if value, ok := m.data[key]; ok {
			found[key] = value
		}
	}
	return found, nil
}

func (m *memoryCache) MSet(_ context.Context, pairs map[string]string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for key, value := range pairs {
		m.data[key] = value
	}
	return nil
}

func (m *memoryCache) Get(ctx context.Context, key string) (string, error) {
	found, _ := m.MGet(ctx, []string{key})
	if value, ok := found[key]; ok {
		return value, nil
	}
	return "", cache.ErrCacheMiss
}

func (m *memoryCache) Set(ctx context.Context, key, value string) error {
	return m.MSet(ctx, map[string]string{key: value})
}

func (m *memoryCache) SetWithTTL(ctx context.Context, key, value string, _ time.Duration) error {
	return m.Set(ctx, key, value)
}
func (m *memoryCache) Delete(context.Context, ...string) error      { return nil }
func (m *memoryCache) Exists(context.Context, string) (bool, error) { return false, nil }
func (m *memoryCache) Ping(context.Context) error                   { return nil }
func (m *memoryCache) Close() error                                 { return nil }

// fakeChain answers balance calls: every balance is 5 USDC, 5 USDT and 5 USDS.
type fakeChain struct {
	calls     atomic.Int64
	broken    atomic.Bool  // every call fails
	brokenFor atomic.Value // calls to this token contract fail
}

func (f *fakeChain) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.calls.Add(1)
	body, _ := io.ReadAll(r.Body)
	token, _ := f.brokenFor.Load().(string)
	if f.broken.Load() || (token != "" && strings.Contains(strings.ToLower(string(body)), token)) {
		http.Error(w, "down", http.StatusInternalServerError)
		return
	}
	amount := "4c4b40" // 5 with 6 decimals
	if strings.Contains(strings.ToLower(string(body)), usds) {
		amount = "4563918244f40000" // 5 with 18 decimals
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": 1, "result": "0x" + strings.Repeat("0", 64-len(amount)) + amount})
}

func newService(t *testing.T, workers, queue int) (*fetcher.Service, *fakeChain, *memoryCache) {
	t.Helper()
	chain := &fakeChain{}
	server := httptest.NewServer(chain)
	t.Cleanup(server.Close)

	cfg := &config.Config{}
	cfg.WorkerPool.MaxWorkers = workers
	cfg.WorkerPool.QueueSize = queue
	cfg.Chains.Ethereum = config.EthereumConfig{RPCURL: server.URL, USDCAddress: usdc, USDTAddress: usdt, USDSAddress: usds}

	store := &memoryCache{data: make(map[string]string)}
	manager := &rpc.Manager{Ethereum: rpc.NewEVMClient("ethereum", server.URL, 5*time.Second, 0)}
	return fetcher.NewService(store, manager, cfg), chain, store
}

func TestSingleAddressAddsUpAndCaches(t *testing.T) {
	service, chain, _ := newService(t, 5, 10)
	for i, wantHit := range []bool{false, true} {
		balance, meta, err := service.FetchSingleAddress(context.Background(), addr)
		if err != nil {
			t.Fatal(err)
		}
		if balance.TotalUSD != 15 || len(balance.Errors) != 0 {
			t.Errorf("lookup %d: total %v, errors %v; want 15 and none", i, balance.TotalUSD, balance.Errors)
		}
		if meta.CacheHit != wantHit {
			t.Errorf("lookup %d: cache hit %v, want %v", i, meta.CacheHit, wantHit)
		}
	}
	if calls := chain.calls.Load(); calls != 3 {
		t.Errorf("made %d RPC calls, want 3", calls)
	}
}

func TestFailedLookupIsNotAZeroBalance(t *testing.T) {
	service, chain, store := newService(t, 5, 10)
	chain.broken.Store(true)

	if _, _, err := service.FetchSingleAddress(context.Background(), addr); !errors.Is(err, fetcher.ErrAllFailed) {
		t.Errorf("single lookup error = %v, want ErrAllFailed", err)
	}
	batch, err := service.FetchBatchAddresses(context.Background(), []string{addr}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if batch.Successful != 0 || batch.Failed != 1 || batch.Results[0].Error == "" {
		t.Errorf("batch reported %d successful, %d failed; want 0 and 1", batch.Successful, batch.Failed)
	}
	if len(store.data) != 0 {
		t.Errorf("failed lookups were cached: %v", store.data)
	}

	chain.broken.Store(false)
	balance, _, err := service.FetchSingleAddress(context.Background(), addr)
	if err != nil || balance.TotalUSD != 15 {
		t.Errorf("after recovery: balance %+v, error %v; want a total of 15", balance, err)
	}
}

func TestOneFailedTokenIsReportedAndLeftOut(t *testing.T) {
	service, chain, _ := newService(t, 5, 10)
	chain.brokenFor.Store(usdt)

	balance, _, err := service.FetchSingleAddress(context.Background(), addr)
	if err != nil {
		t.Fatal(err)
	}
	if balance.TotalUSD != 10 || balance.Chains.Ethereum.USDT != "" {
		t.Errorf("total %v, usdt %q; want 10 and empty", balance.TotalUSD, balance.Chains.Ethereum.USDT)
	}
	if len(balance.Errors) != 1 || balance.Errors[0].Chain != "ethereum" || balance.Errors[0].Token != "usdt" {
		t.Errorf("errors = %+v, want one for ethereum usdt", balance.Errors)
	}
}

func TestLargeBatchFinishes(t *testing.T) {
	// Far more jobs than the workers and both queues can hold at once
	service, chain, _ := newService(t, 4, 5)
	addresses := make([]string, 300)
	for i := range addresses {
		addresses[i] = fmt.Sprintf("0x%040x", i+1)
	}

	done := make(chan *models.BatchBalanceResponse, 1)
	go func() {
		batch, _ := service.FetchBatchAddresses(context.Background(), addresses, nil)
		done <- batch
	}()
	select {
	case batch := <-done:
		if batch.Successful != 300 || batch.TotalValueUSD != 4500 {
			t.Errorf("%d successful, total %v; want 300 and 4500", batch.Successful, batch.TotalValueUSD)
		}
		if calls := chain.calls.Load(); calls != 900 {
			t.Errorf("made %d RPC calls, want 900 (3 per address)", calls)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("batch did not finish")
	}
}

func TestBatchFilterAndBadAddress(t *testing.T) {
	service, _, _ := newService(t, 5, 10)
	batch, err := service.FetchBatchAddresses(context.Background(), []string{addr, "nonsense"},
		&models.RequestOptions{Tokens: []string{"usdc"}})
	if err != nil {
		t.Fatal(err)
	}
	if batch.Successful != 1 || batch.Failed != 1 || batch.TotalValueUSD != 5 {
		t.Errorf("%d successful, %d failed, total %v; want 1, 1 and 5", batch.Successful, batch.Failed, batch.TotalValueUSD)
	}
}

func TestBatchRequestRejectsUnknownNames(t *testing.T) {
	for _, options := range []*models.RequestOptions{{Chains: []string{"bitcoin"}}, {Tokens: []string{"dai"}}} {
		request := &models.BatchBalanceRequest{Addresses: []string{addr}, Options: options}
		if request.Validate(10) == nil {
			t.Errorf("options %+v were accepted", options)
		}
	}
}
