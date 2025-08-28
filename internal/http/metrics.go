package http

import (
	"encoding/json"
	"net/http"
	"runtime"
	"sync/atomic"
	"time"
)

// Metrics tracks various application metrics
type Metrics struct {
	// Request metrics
	TotalRequests      int64 `json:"total_requests"`
	SuccessfulRequests int64 `json:"successful_requests"`
	FailedRequests     int64 `json:"failed_requests"`

	// Backend metrics
	BackendRequests map[string]int64 `json:"backend_requests"`
	BackendErrors   map[string]int64 `json:"backend_errors"`

	// Response time metrics
	AverageResponseTime float64 `json:"average_response_time_ms"`
	totalResponseTime   int64

	// System metrics
	Uptime    time.Duration `json:"uptime_seconds"`
	StartTime time.Time     `json:"start_time"`

	// Runtime metrics
	GoRoutines  int     `json:"goroutines"`
	MemoryUsage uint64  `json:"memory_usage_bytes"`
	CPUUsage    float64 `json:"cpu_usage_percent"`
}

// MetricsCollector collects and manages application metrics
type MetricsCollector struct {
	metrics   *Metrics
	startTime time.Time
}

// NewMetricsCollector creates a new metrics collector
func NewMetricsCollector() *MetricsCollector {
	now := time.Now()
	return &MetricsCollector{
		metrics: &Metrics{
			BackendRequests: make(map[string]int64),
			BackendErrors:   make(map[string]int64),
			StartTime:       now,
		},
		startTime: now,
	}
}

// RecordRequest records a new request
func (mc *MetricsCollector) RecordRequest(success bool, responseTime time.Duration) {
	atomic.AddInt64(&mc.metrics.TotalRequests, 1)

	if success {
		atomic.AddInt64(&mc.metrics.SuccessfulRequests, 1)
	} else {
		atomic.AddInt64(&mc.metrics.FailedRequests, 1)
	}

	// Update response time
	atomic.AddInt64(&mc.metrics.totalResponseTime, responseTime.Nanoseconds())
	totalRequests := atomic.LoadInt64(&mc.metrics.TotalRequests)
	if totalRequests > 0 {
		avgNanos := atomic.LoadInt64(&mc.metrics.totalResponseTime) / totalRequests
		mc.metrics.AverageResponseTime = float64(avgNanos) / 1_000_000 // Convert to milliseconds
	}
}

// RecordBackendRequest records a request to a specific backend
func (mc *MetricsCollector) RecordBackendRequest(backendName string, success bool) {
	if mc.metrics.BackendRequests[backendName] == 0 {
		mc.metrics.BackendRequests[backendName] = 0
	}
	if mc.metrics.BackendErrors[backendName] == 0 {
		mc.metrics.BackendErrors[backendName] = 0
	}

	mc.metrics.BackendRequests[backendName]++

	if !success {
		mc.metrics.BackendErrors[backendName]++
	}
}

// UpdateSystemMetrics updates system-level metrics
func (mc *MetricsCollector) UpdateSystemMetrics() {
	mc.metrics.Uptime = time.Since(mc.startTime)
	mc.metrics.GoRoutines = runtime.NumGoroutine()

	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)
	mc.metrics.MemoryUsage = memStats.Alloc
}

// GetMetrics returns a copy of current metrics
func (mc *MetricsCollector) GetMetrics() Metrics {
	mc.UpdateSystemMetrics()

	// Create a copy to avoid race conditions
	return Metrics{
		TotalRequests:       atomic.LoadInt64(&mc.metrics.TotalRequests),
		SuccessfulRequests:  atomic.LoadInt64(&mc.metrics.SuccessfulRequests),
		FailedRequests:      atomic.LoadInt64(&mc.metrics.FailedRequests),
		BackendRequests:     copyMap(mc.metrics.BackendRequests),
		BackendErrors:       copyMap(mc.metrics.BackendErrors),
		AverageResponseTime: mc.metrics.AverageResponseTime,
		Uptime:              mc.metrics.Uptime,
		StartTime:           mc.metrics.StartTime,
		GoRoutines:          mc.metrics.GoRoutines,
		MemoryUsage:         mc.metrics.MemoryUsage,
		CPUUsage:            mc.metrics.CPUUsage,
	}
}

// copyMap creates a copy of a map to avoid race conditions
func copyMap(original map[string]int64) map[string]int64 {
	copy := make(map[string]int64)
	for k, v := range original {
		copy[k] = v
	}
	return copy
}

// MetricsHandler handles metrics endpoint requests
func MetricsHandler(collector *MetricsCollector) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		metrics := collector.GetMetrics()

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		if err := json.NewEncoder(w).Encode(metrics); err != nil {
			http.Error(w, "Failed to encode metrics", http.StatusInternalServerError)
			return
		}
	}
}

// MetricsMiddleware provides metrics collection middleware
type MetricsMiddleware struct {
	collector *MetricsCollector
}

// NewMetricsMiddleware creates a new metrics middleware
func NewMetricsMiddleware(collector *MetricsCollector) *MetricsMiddleware {
	return &MetricsMiddleware{
		collector: collector,
	}
}

// Handler returns an HTTP handler that collects metrics
func (mm *MetricsMiddleware) Handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Create a response writer that captures status code
		recorder := &responseRecorder{
			ResponseWriter: w,
			statusCode:     http.StatusOK,
		}

		// Call next handler
		next.ServeHTTP(recorder, r)

		// Record metrics
		duration := time.Since(start)
		success := recorder.statusCode >= 200 && recorder.statusCode < 400
		mm.collector.RecordRequest(success, duration)
	})
}

// responseRecorder wraps http.ResponseWriter to capture status code
type responseRecorder struct {
	http.ResponseWriter
	statusCode int
}

// WriteHeader captures the status code
func (rr *responseRecorder) WriteHeader(code int) {
	rr.statusCode = code
	rr.ResponseWriter.WriteHeader(code)
}
