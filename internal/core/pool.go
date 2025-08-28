package core

import (
	"net"
	"net/http"
	"sync"
	"time"
)

// ConnectionPool manages HTTP connections to backends
type ConnectionPool struct {
	client   *http.Client
	mu       sync.RWMutex
	pools    map[string]*http.Client
	maxConns int
}

// NewConnectionPool creates a new connection pool
func NewConnectionPool(maxConns int) *ConnectionPool {
	transport := &http.Transport{
		MaxIdleConns:        maxConns,
		MaxIdleConnsPerHost: maxConns / 4,
		IdleConnTimeout:     90 * time.Second,
		TLSHandshakeTimeout: 10 * time.Second,
		DialContext: (&net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
	}

	return &ConnectionPool{
		client: &http.Client{
			Transport: transport,
			Timeout:   30 * time.Second,
		},
		pools:    make(map[string]*http.Client),
		maxConns: maxConns,
	}
}

// GetClient returns an HTTP client for the specified backend
func (cp *ConnectionPool) GetClient(backendURL string) *http.Client {
	cp.mu.RLock()
	client, exists := cp.pools[backendURL]
	cp.mu.RUnlock()

	if exists {
		return client
	}

	cp.mu.Lock()
	defer cp.mu.Unlock()

	// Check again in case another goroutine created it
	if client, exists := cp.pools[backendURL]; exists {
		return client
	}

	// Create new client for this backend
	transport := &http.Transport{
		MaxIdleConns:        cp.maxConns / 10,
		MaxIdleConnsPerHost: cp.maxConns / 20,
		IdleConnTimeout:     90 * time.Second,
		TLSHandshakeTimeout: 10 * time.Second,
		DialContext: (&net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
	}

	client = &http.Client{
		Transport: transport,
		Timeout:   30 * time.Second,
	}

	cp.pools[backendURL] = client
	return client
}

// Close closes all connections in the pool
func (cp *ConnectionPool) Close() {
	cp.mu.Lock()
	defer cp.mu.Unlock()

	for _, client := range cp.pools {
		if transport, ok := client.Transport.(*http.Transport); ok {
			transport.CloseIdleConnections()
		}
	}
}

// RequestTracker tracks active requests to backends
type RequestTracker struct {
	mu      sync.RWMutex
	active  map[string]int
	total   map[string]int64
	errors  map[string]int64
	latency map[string]*LatencyTracker
}

// LatencyTracker tracks latency statistics
type LatencyTracker struct {
	total time.Duration
	count int64
	min   time.Duration
	max   time.Duration
}

// NewRequestTracker creates a new request tracker
func NewRequestTracker() *RequestTracker {
	return &RequestTracker{
		active:  make(map[string]int),
		total:   make(map[string]int64),
		errors:  make(map[string]int64),
		latency: make(map[string]*LatencyTracker),
	}
}

// StartRequest marks the beginning of a request to a backend
func (rt *RequestTracker) StartRequest(backendName string) func(error) {
	start := time.Now()

	rt.mu.Lock()
	rt.active[backendName]++
	rt.total[backendName]++
	rt.mu.Unlock()

	return func(err error) {
		duration := time.Since(start)

		rt.mu.Lock()
		defer rt.mu.Unlock()

		rt.active[backendName]--

		if err != nil {
			rt.errors[backendName]++
		}

		// Update latency tracking
		if _, exists := rt.latency[backendName]; !exists {
			rt.latency[backendName] = &LatencyTracker{
				min: duration,
				max: duration,
			}
		}

		tracker := rt.latency[backendName]
		tracker.total += duration
		tracker.count++

		if duration < tracker.min {
			tracker.min = duration
		}
		if duration > tracker.max {
			tracker.max = duration
		}
	}
}

// GetActiveCount returns the number of active requests for a backend
func (rt *RequestTracker) GetActiveCount(backendName string) int {
	rt.mu.RLock()
	defer rt.mu.RUnlock()
	return rt.active[backendName]
}

// GetStats returns statistics for all backends
func (rt *RequestTracker) GetStats() map[string]BackendStats {
	rt.mu.RLock()
	defer rt.mu.RUnlock()

	stats := make(map[string]BackendStats)

	for backend := range rt.total {
		stat := BackendStats{
			ActiveRequests: rt.active[backend],
			TotalRequests:  rt.total[backend],
			ErrorCount:     rt.errors[backend],
		}

		if tracker, exists := rt.latency[backend]; exists && tracker.count > 0 {
			stat.AverageLatency = tracker.total / time.Duration(tracker.count)
			stat.MinLatency = tracker.min
			stat.MaxLatency = tracker.max
		}

		stats[backend] = stat
	}

	return stats
}

// BackendStats represents statistics for a backend
type BackendStats struct {
	ActiveRequests int           `json:"active_requests"`
	TotalRequests  int64         `json:"total_requests"`
	ErrorCount     int64         `json:"error_count"`
	AverageLatency time.Duration `json:"average_latency"`
	MinLatency     time.Duration `json:"min_latency"`
	MaxLatency     time.Duration `json:"max_latency"`
}

// CircuitBreaker implements circuit breaker pattern for backends
type CircuitBreaker struct {
	mu           sync.RWMutex
	state        CircuitState
	failures     int
	lastFailTime time.Time
	threshold    int
	timeout      time.Duration
}

// CircuitState represents the state of a circuit breaker
type CircuitState int

const (
	StateClosed CircuitState = iota
	StateOpen
	StateHalfOpen
)

// NewCircuitBreaker creates a new circuit breaker
func NewCircuitBreaker(threshold int, timeout time.Duration) *CircuitBreaker {
	return &CircuitBreaker{
		state:     StateClosed,
		threshold: threshold,
		timeout:   timeout,
	}
}

// Allow checks if a request should be allowed through the circuit breaker
func (cb *CircuitBreaker) Allow() bool {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	switch cb.state {
	case StateClosed:
		return true
	case StateOpen:
		if time.Since(cb.lastFailTime) >= cb.timeout {
			cb.state = StateHalfOpen
			return true
		}
		return false
	case StateHalfOpen:
		return true
	}

	return false
}

// RecordSuccess records a successful request
func (cb *CircuitBreaker) RecordSuccess() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.failures = 0
	cb.state = StateClosed
}

// RecordFailure records a failed request
func (cb *CircuitBreaker) RecordFailure() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.failures++
	cb.lastFailTime = time.Now()

	if cb.failures >= cb.threshold {
		cb.state = StateOpen
	}
}
