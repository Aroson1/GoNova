package core

import (
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"sync"

	"github.com/Aroson1/gonova/internal/config"
	httphandlers "github.com/Aroson1/gonova/internal/http"
)

// LoadBalancer represents the main load balancer
type LoadBalancer struct {
	config   *config.Config
	backends []*Backend
	strategy BalancingStrategy
	mutex    sync.RWMutex
}

// Backend represents a backend server
type Backend struct {
	Name    string
	URL     *url.URL
	Proxy   *httputil.ReverseProxy
	Weight  int
	Enabled bool
	Health  HealthStatus
}

// HealthStatus represents the health status of a backend
type HealthStatus struct {
	Healthy   bool
	LastCheck string
}

// BalancingStrategy defines the interface for load balancing strategies
type BalancingStrategy interface {
	SelectBackend(backends []*Backend) *Backend
}

// NewLoadBalancer creates a new load balancer instance
func NewLoadBalancer(cfg *config.Config) (*LoadBalancer, error) {
	lb := &LoadBalancer{
		config:   cfg,
		backends: make([]*Backend, 0),
	}

	// Initialize backends
	for _, backendCfg := range cfg.LoadBalancer.Backends {
		backend, err := lb.createBackend(backendCfg)
		if err != nil {
			return nil, fmt.Errorf("failed to create backend %s: %w", backendCfg.Name, err)
		}
		lb.backends = append(lb.backends, backend)
	}

	// Initialize balancing strategy
	strategy, err := lb.createStrategy(cfg.LoadBalancer.Strategy)
	if err != nil {
		return nil, fmt.Errorf("failed to create balancing strategy: %w", err)
	}
	lb.strategy = strategy

	return lb, nil
}

// createBackend creates a new backend from configuration
func (lb *LoadBalancer) createBackend(cfg config.BackendConfig) (*Backend, error) {
	targetURL, err := url.Parse(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("invalid backend URL: %w", err)
	}

	proxy := httputil.NewSingleHostReverseProxy(targetURL)

	// Customize proxy error handler
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		http.Error(w, "Bad Gateway", http.StatusBadGateway)
	}

	return &Backend{
		Name:    cfg.Name,
		URL:     targetURL,
		Proxy:   proxy,
		Weight:  cfg.Weight,
		Enabled: cfg.Enabled,
		Health: HealthStatus{
			Healthy:   true, // Assuming healthy initially
			LastCheck: "N/A",
		},
	}, nil
}

// createStrategy creates a balancing strategy based on configuration
func (lb *LoadBalancer) createStrategy(strategyName string) (BalancingStrategy, error) {
	switch strategyName {
	case "round_robin":
		return &RoundRobinStrategy{}, nil
	case "random":
		return &RandomStrategy{}, nil
	case "least_connections":
		return &LeastConnectionsStrategy{}, nil
	case "ewma":
		return &EWMAStrategy{}, nil
	default:
		return nil, fmt.Errorf("unknown balancing strategy: %s", strategyName)
	}
}

// ServeHTTP implements the http.Handler interface
func (lb *LoadBalancer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Handle health check endpoint
	if strings.HasPrefix(r.URL.Path, "/health") {
		httphandlers.HealthHandler(w, r)
		return
	}

	lb.mutex.RLock()
	backend := lb.strategy.SelectBackend(lb.backends)
	lb.mutex.RUnlock()

	if backend == nil {
		http.Error(w, "No healthy backends available", http.StatusServiceUnavailable)
		return
	}

	// Forward the request to the selected backend
	backend.Proxy.ServeHTTP(w, r)
}

// GetBackends returns the list of backends
func (lb *LoadBalancer) GetBackends() []*Backend {
	lb.mutex.RLock()
	defer lb.mutex.RUnlock()

	// Return a copy to prevent external modification
	backends := make([]*Backend, len(lb.backends))
	copy(backends, lb.backends)
	return backends
}

// AddBackend adds a new backend to the load balancer
func (lb *LoadBalancer) AddBackend(cfg config.BackendConfig) error {
	backend, err := lb.createBackend(cfg)
	if err != nil {
		return err
	}

	lb.mutex.Lock()
	lb.backends = append(lb.backends, backend)
	lb.mutex.Unlock()

	return nil
}

// RemoveBackend removes a backend by name
func (lb *LoadBalancer) RemoveBackend(name string) bool {
	lb.mutex.Lock()
	defer lb.mutex.Unlock()

	for i, backend := range lb.backends {
		if backend.Name == name {
			lb.backends = append(lb.backends[:i], lb.backends[i+1:]...)
			return true
		}
	}
	return false
}

// UpdateBackendHealth updates the health status of a backend
func (lb *LoadBalancer) UpdateBackendHealth(name string, healthy bool, lastCheck string) {
	lb.mutex.Lock()
	defer lb.mutex.Unlock()

	for _, backend := range lb.backends {
		if backend.Name == name {
			backend.Health.Healthy = healthy
			backend.Health.LastCheck = lastCheck
			break
		}
	}
}
