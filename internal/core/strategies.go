package core

import (
	"math/rand"
	"sync"
	"sync/atomic"
	"time"
)

// RoundRobinStrategy implements round-robin load balancing
type RoundRobinStrategy struct {
	current uint64
}

// SelectBackend selects the next backend using round-robin algorithm
func (rr *RoundRobinStrategy) SelectBackend(backends []*Backend) *Backend {
	if len(backends) == 0 {
		return nil
	}

	// Filter healthy and enabled backends
	healthy := make([]*Backend, 0)
	for _, backend := range backends {
		if backend.Enabled && backend.Health.Healthy {
			healthy = append(healthy, backend)
		}
	}

	if len(healthy) == 0 {
		return nil
	}

	// Round-robin selection
	next := atomic.AddUint64(&rr.current, 1)
	return healthy[(next-1)%uint64(len(healthy))]
}

// RandomStrategy implements random load balancing
type RandomStrategy struct {
	rand *rand.Rand
}

// NewRandomStrategy creates a new random strategy
func NewRandomStrategy() *RandomStrategy {
	return &RandomStrategy{
		rand: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// SelectBackend selects a random backend
func (rs *RandomStrategy) SelectBackend(backends []*Backend) *Backend {
	if len(backends) == 0 {
		return nil
	}

	// Filter healthy and enabled backends
	healthy := make([]*Backend, 0)
	for _, backend := range backends {
		if backend.Enabled && backend.Health.Healthy {
			healthy = append(healthy, backend)
		}
	}

	if len(healthy) == 0 {
		return nil
	}

	// Random selection
	index := rs.rand.Intn(len(healthy))
	return healthy[index]
}

// LeastConnectionsStrategy implements least connections load balancing
type LeastConnectionsStrategy struct {
	connections map[string]*int64
	mutex       sync.RWMutex
}

// NewLeastConnectionsStrategy creates a new least connections strategy
func NewLeastConnectionsStrategy() *LeastConnectionsStrategy {
	return &LeastConnectionsStrategy{
		connections: make(map[string]*int64),
	}
}

// SelectBackend selects the backend with the least connections
func (lc *LeastConnectionsStrategy) SelectBackend(backends []*Backend) *Backend {
	if len(backends) == 0 {
		return nil
	}

	// Filter healthy and enabled backends
	healthy := make([]*Backend, 0)
	for _, backend := range backends {
		if backend.Enabled && backend.Health.Healthy {
			healthy = append(healthy, backend)
		}
	}

	if len(healthy) == 0 {
		return nil
	}

	// Initialize connection counters for new backends
	lc.mutex.Lock()
	for _, backend := range healthy {
		if _, exists := lc.connections[backend.Name]; !exists {
			lc.connections[backend.Name] = new(int64)
		}
	}
	lc.mutex.Unlock()

	// Find backend with least connections
	var selected *Backend
	var minConnections int64 = -1

	lc.mutex.RLock()
	for _, backend := range healthy {
		connections := atomic.LoadInt64(lc.connections[backend.Name])
		if minConnections == -1 || connections < minConnections {
			minConnections = connections
			selected = backend
		}
	}
	lc.mutex.RUnlock()

	// Increment connection count for selected backend
	if selected != nil {
		lc.mutex.RLock()
		if counter, exists := lc.connections[selected.Name]; exists {
			atomic.AddInt64(counter, 1)
		}
		lc.mutex.RUnlock()
	}

	return selected
}

// DecrementConnections decrements the connection count for a backend
func (lc *LeastConnectionsStrategy) DecrementConnections(backendName string) {
	lc.mutex.RLock()
	if counter, exists := lc.connections[backendName]; exists {
		atomic.AddInt64(counter, -1)
	}
	lc.mutex.RUnlock()
}

// EWMAStrategy implements Exponentially Weighted Moving Average load balancing
// This is a latency-aware strategy that selects backends based on response times
type EWMAStrategy struct {
	latencies map[string]*EWMALatency
}

// EWMALatency tracks the exponentially weighted moving average of response times
type EWMALatency struct {
	value float64
	alpha float64 // smoothing factor
}

// NewEWMAStrategy creates a new EWMA strategy
func NewEWMAStrategy() *EWMAStrategy {
	return &EWMAStrategy{
		latencies: make(map[string]*EWMALatency),
	}
}

// SelectBackend selects the backend with the lowest EWMA latency
func (ewma *EWMAStrategy) SelectBackend(backends []*Backend) *Backend {
	if len(backends) == 0 {
		return nil
	}

	// Filter healthy and enabled backends
	healthy := make([]*Backend, 0)
	for _, backend := range backends {
		if backend.Enabled && backend.Health.Healthy {
			healthy = append(healthy, backend)
		}
	}

	if len(healthy) == 0 {
		return nil
	}

	// Initialize latency tracking for new backends
	for _, backend := range healthy {
		if _, exists := ewma.latencies[backend.Name]; !exists {
			ewma.latencies[backend.Name] = &EWMALatency{
				value: 0.0,
				alpha: 0.1, // 10% weight for new observations
			}
		}
	}

	// Find backend with lowest latency
	var selected *Backend
	var minLatency float64 = -1

	for _, backend := range healthy {
		latency := ewma.latencies[backend.Name].value
		if minLatency == -1 || latency < minLatency {
			minLatency = latency
			selected = backend
		}
	}

	return selected
}

// UpdateLatency updates the EWMA latency for a backend
func (ewma *EWMAStrategy) UpdateLatency(backendName string, latency float64) {
	if ewmaLatency, exists := ewma.latencies[backendName]; exists {
		if ewmaLatency.value == 0.0 {
			// First observation
			ewmaLatency.value = latency
		} else {
			// EWMA calculation: new_value = alpha * observation + (1 - alpha) * old_value
			ewmaLatency.value = ewmaLatency.alpha*latency + (1-ewmaLatency.alpha)*ewmaLatency.value
		}
	}
}
