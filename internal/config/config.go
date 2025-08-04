package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// Config represents the main configuration structure
type Config struct {
	Server        ServerConfig        `yaml:"server"`
	LoadBalancer  LoadBalancerConfig  `yaml:"load_balancer"`
	Auth          AuthConfig          `yaml:"auth"`
	RateLimit     RateLimitConfig     `yaml:"rate_limit"`
	Observability ObservabilityConfig `yaml:"observability"`
	Discovery     DiscoveryConfig     `yaml:"discovery"`
}

// ServerConfig contains server-related settings
type ServerConfig struct {
	Host         string        `yaml:"host"`
	Port         int           `yaml:"port"`
	ReadTimeout  time.Duration `yaml:"read_timeout"`
	WriteTimeout time.Duration `yaml:"write_timeout"`
	IdleTimeout  time.Duration `yaml:"idle_timeout"`
	TLS          TLSConfig     `yaml:"tls"`
}

// TLSConfig contains TLS settings
type TLSConfig struct {
	Enabled  bool   `yaml:"enabled"`
	CertFile string `yaml:"cert_file"`
	KeyFile  string `yaml:"key_file"`
}

// LoadBalancerConfig contains load balancer settings
type LoadBalancerConfig struct {
	Strategy    string            `yaml:"strategy"` // round_robin, least_connections, ewma, random
	HealthCheck HealthCheckConfig `yaml:"health_check"`
	Backends    []BackendConfig   `yaml:"backends"`
}

// HealthCheckConfig contains health check settings
type HealthCheckConfig struct {
	Enabled  bool          `yaml:"enabled"`
	Path     string        `yaml:"path"`
	Interval time.Duration `yaml:"interval"`
	Timeout  time.Duration `yaml:"timeout"`
}

// BackendConfig represents a backend server
type BackendConfig struct {
	Name    string `yaml:"name"`
	URL     string `yaml:"url"`
	Weight  int    `yaml:"weight"`
	Enabled bool   `yaml:"enabled"`
}

// AuthConfig contains authentication settings
type AuthConfig struct {
	Enabled bool         `yaml:"enabled"`
	JWT     JWTConfig    `yaml:"jwt"`
	OAuth2  OAuth2Config `yaml:"oauth2"`
}

// JWTConfig contains JWT settings
type JWTConfig struct {
	Secret    string        `yaml:"secret"`
	ExpiresIn time.Duration `yaml:"expires_in"`
}

// OAuth2Config contains OAuth2 settings
type OAuth2Config struct {
	Enabled      bool   `yaml:"enabled"`
	ClientID     string `yaml:"client_id"`
	ClientSecret string `yaml:"client_secret"`
	RedirectURL  string `yaml:"redirect_url"`
}

// RateLimitConfig contains rate limiting settings
type RateLimitConfig struct {
	Enabled bool        `yaml:"enabled"`
	Redis   RedisConfig `yaml:"redis"`
	Rules   []RateRule  `yaml:"rules"`
}

// RedisConfig contains Redis connection settings
type RedisConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
}

// RateRule represents a rate limiting rule
type RateRule struct {
	Path   string `yaml:"path"`
	Method string `yaml:"method"`
	Limit  int    `yaml:"limit"`
	Window string `yaml:"window"`
}

// ObservabilityConfig contains observability settings
type ObservabilityConfig struct {
	Metrics MetricsConfig `yaml:"metrics"`
	Tracing TracingConfig `yaml:"tracing"`
	Logging LoggingConfig `yaml:"logging"`
}

// MetricsConfig contains metrics settings
type MetricsConfig struct {
	Enabled bool   `yaml:"enabled"`
	Path    string `yaml:"path"`
	Port    int    `yaml:"port"`
}

// TracingConfig contains tracing settings
type TracingConfig struct {
	Enabled  bool   `yaml:"enabled"`
	Endpoint string `yaml:"endpoint"`
	Service  string `yaml:"service"`
}

// LoggingConfig contains logging settings
type LoggingConfig struct {
	Level  string `yaml:"level"`
	Format string `yaml:"format"` // json, text
	Output string `yaml:"output"` // stdout, file
	File   string `yaml:"file"`
}

// DiscoveryConfig contains service discovery settings
type DiscoveryConfig struct {
	Enabled  bool   `yaml:"enabled"`
	Type     string `yaml:"type"` // consul, etcd
	Endpoint string `yaml:"endpoint"`
}

// LoadConfig loads configuration from a YAML file
func LoadConfig(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	// Set defaults
	setDefaults(&config)

	return &config, nil
}

// setDefaults sets default values for configuration
func setDefaults(config *Config) {
	// Server defaults
	if config.Server.Host == "" {
		config.Server.Host = "0.0.0.0"
	}
	if config.Server.Port == 0 {
		config.Server.Port = 8080
	}
	if config.Server.ReadTimeout == 0 {
		config.Server.ReadTimeout = 30 * time.Second
	}
	if config.Server.WriteTimeout == 0 {
		config.Server.WriteTimeout = 30 * time.Second
	}
	if config.Server.IdleTimeout == 0 {
		config.Server.IdleTimeout = 60 * time.Second
	}

	// Load balancer defaults
	if config.LoadBalancer.Strategy == "" {
		config.LoadBalancer.Strategy = "round_robin"
	}
	if config.LoadBalancer.HealthCheck.Path == "" {
		config.LoadBalancer.HealthCheck.Path = "/health"
	}
	if config.LoadBalancer.HealthCheck.Interval == 0 {
		config.LoadBalancer.HealthCheck.Interval = 30 * time.Second
	}
	if config.LoadBalancer.HealthCheck.Timeout == 0 {
		config.LoadBalancer.HealthCheck.Timeout = 5 * time.Second
	}

	// Auth defaults
	if config.Auth.JWT.ExpiresIn == 0 {
		config.Auth.JWT.ExpiresIn = 24 * time.Hour
	}

	// Rate limit defaults
	if config.RateLimit.Redis.Host == "" {
		config.RateLimit.Redis.Host = "localhost"
	}
	if config.RateLimit.Redis.Port == 0 {
		config.RateLimit.Redis.Port = 6379
	}

	// Observability defaults
	if config.Observability.Metrics.Path == "" {
		config.Observability.Metrics.Path = "/metrics"
	}
	if config.Observability.Metrics.Port == 0 {
		config.Observability.Metrics.Port = 9090
	}
	if config.Observability.Tracing.Service == "" {
		config.Observability.Tracing.Service = "gonova"
	}
	if config.Observability.Logging.Level == "" {
		config.Observability.Logging.Level = "info"
	}
	if config.Observability.Logging.Format == "" {
		config.Observability.Logging.Format = "json"
	}
	if config.Observability.Logging.Output == "" {
		config.Observability.Logging.Output = "stdout"
	}
}
