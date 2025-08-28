package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Aroson1/gonova/internal/auth"
	"github.com/Aroson1/gonova/internal/config"
	"github.com/Aroson1/gonova/internal/core"
	httphandlers "github.com/Aroson1/gonova/internal/http"
	"github.com/Aroson1/gonova/internal/ratelimit"
)

const (
	defaultConfigPath = "config.yaml"
	appName           = "GoNova"
	version           = "v0.1.0"
)

func main() {
	var (
		configPath  = flag.String("config", defaultConfigPath, "Path to configuration file")
		showVersion = flag.Bool("version", false, "Show version information")
	)
	flag.Parse()

	if *showVersion {
		fmt.Printf("%s %s\n", appName, version)
		os.Exit(0)
	}

	// Load configuration
	cfg, err := config.LoadConfig(*configPath)
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Create load balancer instance
	lb, err := core.NewLoadBalancer(cfg)
	if err != nil {
		log.Fatalf("Failed to create load balancer: %v", err)
	}

	// Create metrics collector
	metricsCollector := httphandlers.NewMetricsCollector()

	// Create health checker
	healthChecker := core.NewHealthChecker(cfg, lb)
	healthChecker.Start()
	defer healthChecker.Stop()

	// Create middleware stack
	var handler http.Handler = lb

	// Add metrics middleware
	metricsMiddleware := httphandlers.NewMetricsMiddleware(metricsCollector)
	handler = metricsMiddleware.Handler(handler)

	// Add rate limiting middleware
	rateLimitMiddleware := ratelimit.NewMiddleware(cfg)
	handler = rateLimitMiddleware.Handler(handler)

	// Add authentication middleware
	authMiddleware := auth.NewAuthMiddleware(cfg)
	handler = authMiddleware.Handler(handler)

	// Create a mux for additional endpoints
	mux := http.NewServeMux()
	mux.Handle("/", handler)
	mux.HandleFunc("/metrics", httphandlers.MetricsHandler(metricsCollector))
	mux.HandleFunc("/login", authMiddleware.LoginHandler)

	// Create HTTP server
	server := &http.Server{
		Addr:         fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port),
		Handler:      mux,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Starting %s %s on %s", appName, version, server.Addr)
		log.Printf("Health endpoint: http://%s/health", server.Addr)
		log.Printf("Metrics endpoint: http://%s/metrics", server.Addr)
		log.Printf("Login endpoint: http://%s/login", server.Addr)

		if cfg.Server.TLS.Enabled {
			if err := server.ListenAndServeTLS(cfg.Server.TLS.CertFile, cfg.Server.TLS.KeyFile); err != nil && err != http.ErrServerClosed {
				log.Fatalf("Failed to start HTTPS server: %v", err)
			}
		} else {
			if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				log.Fatalf("Failed to start HTTP server: %v", err)
			}
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}
