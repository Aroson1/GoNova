package core

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/Aroson1/gonova/internal/config"
)

// HealthChecker manages health checking for backends
type HealthChecker struct {
	config       *config.Config
	loadBalancer *LoadBalancer
	client       *http.Client
	stopCh       chan struct{}
	wg           sync.WaitGroup
}

// NewHealthChecker creates a new health checker
func NewHealthChecker(cfg *config.Config, lb *LoadBalancer) *HealthChecker {
	return &HealthChecker{
		config:       cfg,
		loadBalancer: lb,
		client: &http.Client{
			Timeout: cfg.LoadBalancer.HealthCheck.Timeout,
		},
		stopCh: make(chan struct{}),
	}
}

// Start begins the health checking process
func (hc *HealthChecker) Start() {
	if !hc.config.LoadBalancer.HealthCheck.Enabled {
		return
	}

	hc.wg.Add(1)
	go hc.healthCheckLoop()
}

// Stop stops the health checking process
func (hc *HealthChecker) Stop() {
	close(hc.stopCh)
	hc.wg.Wait()
}

// healthCheckLoop runs the periodic health check
func (hc *HealthChecker) healthCheckLoop() {
	defer hc.wg.Done()

	ticker := time.NewTicker(hc.config.LoadBalancer.HealthCheck.Interval)
	defer ticker.Stop()

	// Perform initial health check
	hc.checkAllBackends()

	for {
		select {
		case <-ticker.C:
			hc.checkAllBackends()
		case <-hc.stopCh:
			return
		}
	}
}

// checkAllBackends checks the health of all backends
func (hc *HealthChecker) checkAllBackends() {
	backends := hc.loadBalancer.GetBackends()

	var wg sync.WaitGroup
	for _, backend := range backends {
		wg.Add(1)
		go func(b *Backend) {
			defer wg.Done()
			hc.checkBackend(b)
		}(backend)
	}
	wg.Wait()
}

// checkBackend checks the health of a single backend
func (hc *HealthChecker) checkBackend(backend *Backend) {
	healthy := hc.performHealthCheck(backend)
	lastCheck := time.Now().Format(time.RFC3339)

	hc.loadBalancer.UpdateBackendHealth(backend.Name, healthy, lastCheck)
}

// performHealthCheck performs the actual health check
func (hc *HealthChecker) performHealthCheck(backend *Backend) bool {
	ctx, cancel := context.WithTimeout(context.Background(), hc.config.LoadBalancer.HealthCheck.Timeout)
	defer cancel()

	healthURL := fmt.Sprintf("%s%s", backend.URL.String(), hc.config.LoadBalancer.HealthCheck.Path)

	req, err := http.NewRequestWithContext(ctx, "GET", healthURL, nil)
	if err != nil {
		return false
	}

	resp, err := hc.client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	// We are considering any 2xx status codes as healthy
	return resp.StatusCode >= 200 && resp.StatusCode < 300
}

// GetBackendHealth returns the health status of all backends
func (hc *HealthChecker) GetBackendHealth() map[string]HealthStatus {
	backends := hc.loadBalancer.GetBackends()
	health := make(map[string]HealthStatus)

	for _, backend := range backends {
		health[backend.Name] = backend.Health
	}

	return health
}
