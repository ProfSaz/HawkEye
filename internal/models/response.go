package models

import "time"

// SingleBalanceResponse represents response for single address lookup
type SingleBalanceResponse struct {
	Address   string            `json:"address"`
	Timestamp time.Time         `json:"timestamp"`
	TotalUSD  float64           `json:"total_usd"`
	Chains    *ChainBalances    `json:"chains"`
	Errors    []BalanceError    `json:"errors,omitempty"`
	Metadata  *ResponseMetadata `json:"metadata"`
}

// BatchBalanceResponse represents response for batch address lookup
type BatchBalanceResponse struct {
	TotalAddresses int                   `json:"total_addresses"`
	Successful     int                   `json:"successful"`
	Failed         int                   `json:"failed"`
	TotalValueUSD  float64               `json:"total_value_usd"`
	Results        []*BatchBalanceResult `json:"results"`
	Performance    *PerformanceMetrics   `json:"performance"`
}

// ResponseMetadata contains metadata about the response
type ResponseMetadata struct {
	CacheHit         bool     `json:"cache_hit"`
	ResponseTimeMs   int64    `json:"response_time_ms"`
	CompatibleChains []string `json:"compatible_chain"`
}

// PerformanceMetrics contains performance statistics
type PerformanceMetrics struct {
	TotalTimeMs  int64  `json:"total_time_ms"`
	CacheHitRate string `json:"cache_hit_rate"`
	RPCCalls     int    `json:"rpc_calls"`
	RedisHits    int    `json:"redis_hits"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
	Code    int    `json:"code,omitempty"`
}

// HealthResponse represents health check response
type HealthResponse struct {
	Status    string    `json:"status"`
	Redis     string    `json:"redis"`
	Timestamp time.Time `json:"timestamp"`
}
