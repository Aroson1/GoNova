package config

import (
	"os"
	"testing"
	"time"
)

func TestLoadConfig(t *testing.T) {
	// Create a temporary config file
	configContent := `
server:
  host: "localhost"
  port: 8080
  read_timeout: 30s
  write_timeout: 30s
  idle_timeout: 60s

load_balancer:
  strategy: "round_robin"
  backends:
    - name: "backend-1"
      url: "http://localhost:3001"
      weight: 1
      enabled: true

auth:
  enabled: false

rate_limit:
  enabled: false

observability:
  metrics:
    enabled: true
    path: "/metrics"
    port: 9090

discovery:
  enabled: false
`

	// Write to temporary file
	tmpFile, err := os.CreateTemp("", "config-test-*.yaml")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.Write([]byte(configContent)); err != nil {
		t.Fatalf("Failed to write to temp file: %v", err)
	}
	tmpFile.Close()

	// Load config
	cfg, err := LoadConfig(tmpFile.Name())
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	// Verify values
	if cfg.Server.Host != "localhost" {
		t.Errorf("Expected host 'localhost', got '%s'", cfg.Server.Host)
	}

	if cfg.Server.Port != 8080 {
		t.Errorf("Expected port 8080, got %d", cfg.Server.Port)
	}

	if cfg.Server.ReadTimeout != 30*time.Second {
		t.Errorf("Expected read timeout 30s, got %v", cfg.Server.ReadTimeout)
	}

	if cfg.LoadBalancer.Strategy != "round_robin" {
		t.Errorf("Expected strategy 'round_robin', got '%s'", cfg.LoadBalancer.Strategy)
	}

	if len(cfg.LoadBalancer.Backends) != 1 {
		t.Errorf("Expected 1 backend, got %d", len(cfg.LoadBalancer.Backends))
	}

	if cfg.LoadBalancer.Backends[0].Name != "backend-1" {
		t.Errorf("Expected backend name 'backend-1', got '%s'", cfg.LoadBalancer.Backends[0].Name)
	}
}

func TestSetDefaults(t *testing.T) {
	cfg := &Config{}
	setDefaults(cfg)

	// Check server defaults
	if cfg.Server.Host != "0.0.0.0" {
		t.Errorf("Expected default host '0.0.0.0', got '%s'", cfg.Server.Host)
	}

	if cfg.Server.Port != 8080 {
		t.Errorf("Expected default port 8080, got %d", cfg.Server.Port)
	}

	if cfg.Server.ReadTimeout != 30*time.Second {
		t.Errorf("Expected default read timeout 30s, got %v", cfg.Server.ReadTimeout)
	}

	// Check load balancer defaults
	if cfg.LoadBalancer.Strategy != "round_robin" {
		t.Errorf("Expected default strategy 'round_robin', got '%s'", cfg.LoadBalancer.Strategy)
	}

	if cfg.LoadBalancer.HealthCheck.Path != "/health" {
		t.Errorf("Expected default health check path '/health', got '%s'", cfg.LoadBalancer.HealthCheck.Path)
	}

	// Check observability defaults
	if cfg.Observability.Metrics.Path != "/metrics" {
		t.Errorf("Expected default metrics path '/metrics', got '%s'", cfg.Observability.Metrics.Path)
	}

	if cfg.Observability.Logging.Level != "info" {
		t.Errorf("Expected default log level 'info', got '%s'", cfg.Observability.Logging.Level)
	}
}
