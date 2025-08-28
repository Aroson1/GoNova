package ratelimit

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Aroson1/gonova/internal/config"
)

// RateLimiter interface defines rate limiting functionality
type RateLimiter interface {
	Allow(key string, limit int, window time.Duration) (bool, error)
	GetInfo(key string) (*RateLimitInfo, error)
}

// RateLimitInfo contains information about current rate limit status
type RateLimitInfo struct {
	Remaining int
	Limit     int
	ResetTime time.Time
}

// InMemoryRateLimiter implements rate limiting using in-memory storage
type InMemoryRateLimiter struct {
	windows map[string]*Window
}

// Window represents a time window for rate limiting
type Window struct {
	Count     int
	StartTime time.Time
	Duration  time.Duration
}

// NewInMemoryRateLimiter creates a new in-memory rate limiter
func NewInMemoryRateLimiter() *InMemoryRateLimiter {
	return &InMemoryRateLimiter{
		windows: make(map[string]*Window),
	}
}

// Allow checks if a request should be allowed based on rate limiting rules
func (rl *InMemoryRateLimiter) Allow(key string, limit int, window time.Duration) (bool, error) {
	now := time.Now()

	// Get or create window for this key
	w, exists := rl.windows[key]
	if !exists || now.Sub(w.StartTime) >= w.Duration {
		// Create new window
		rl.windows[key] = &Window{
			Count:     1,
			StartTime: now,
			Duration:  window,
		}
		return true, nil
	}

	// Check if within limits
	if w.Count >= limit {
		return false, nil
	}

	// Increment counter
	w.Count++
	return true, nil
}

// GetInfo returns current rate limit information for a key
func (rl *InMemoryRateLimiter) GetInfo(key string) (*RateLimitInfo, error) {
	w, exists := rl.windows[key]
	if !exists {
		return &RateLimitInfo{
			Remaining: 0,
			Limit:     0,
			ResetTime: time.Now(),
		}, nil
	}

	return &RateLimitInfo{
		Remaining: max(0, w.Count),
		Limit:     w.Count,
		ResetTime: w.StartTime.Add(w.Duration),
	}, nil
}

// Middleware creates an HTTP middleware for rate limiting
type Middleware struct {
	limiter RateLimiter
	config  *config.Config
}

// NewMiddleware creates a new rate limiting middleware
func NewMiddleware(cfg *config.Config) *Middleware {
	var limiter RateLimiter

	// For now, use in-memory rate limiter
	// TODO: Implement Redis rate limiter
	limiter = NewInMemoryRateLimiter()

	return &Middleware{
		limiter: limiter,
		config:  cfg,
	}
}

// Handler returns an HTTP handler that applies rate limiting
func (m *Middleware) Handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !m.config.RateLimit.Enabled {
			next.ServeHTTP(w, r)
			return
		}

		// Find matching rule
		rule := m.findMatchingRule(r)
		if rule == nil {
			next.ServeHTTP(w, r)
			return
		}

		// Generate key for rate limiting
		key := m.generateKey(r, rule)

		// Check rate limit
		allowed, err := m.limiter.Allow(key, rule.Limit, time.Hour) // Assuming 1 hour window
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		if !allowed {
			w.Header().Set("X-RateLimit-Limit", strconv.Itoa(rule.Limit))
			w.Header().Set("X-RateLimit-Remaining", "0")
			http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
			return
		}

		// Get rate limit info for headers
		info, _ := m.limiter.GetInfo(key)
		if info != nil {
			w.Header().Set("X-RateLimit-Limit", strconv.Itoa(info.Limit))
			w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(info.Remaining))
			w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(info.ResetTime.Unix(), 10))
		}

		next.ServeHTTP(w, r)
	})
}

// findMatchingRule finds the first rate limiting rule that matches the request
func (m *Middleware) findMatchingRule(r *http.Request) *config.RateRule {
	for _, rule := range m.config.RateLimit.Rules {
		if m.matchesRule(r, &rule) {
			return &rule
		}
	}
	return nil
}

// matchesRule checks if a request matches a rate limiting rule
func (m *Middleware) matchesRule(r *http.Request, rule *config.RateRule) bool {
	// Check method
	if rule.Method != "*" && rule.Method != r.Method {
		return false
	}

	// Check path (simple wildcard matching)
	if rule.Path != "*" {
		if strings.HasSuffix(rule.Path, "*") {
			prefix := strings.TrimSuffix(rule.Path, "*")
			if !strings.HasPrefix(r.URL.Path, prefix) {
				return false
			}
		} else if rule.Path != r.URL.Path {
			return false
		}
	}

	return true
}

// generateKey generates a unique key for rate limiting based on the request
func (m *Middleware) generateKey(r *http.Request, rule *config.RateRule) string {
	// Use client IP as the key
	clientIP := getClientIP(r)
	return fmt.Sprintf("%s:%s:%s", rule.Path, rule.Method, clientIP)
}

// getClientIP extracts the client IP from the request
func getClientIP(r *http.Request) string {
	// Check X-Forwarded-For header
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		// Get first IP from the list
		ips := strings.Split(xff, ",")
		return strings.TrimSpace(ips[0])
	}

	// Check X-Real-IP header
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}

	// Fall back to remote address
	ip := r.RemoteAddr
	if colon := strings.LastIndex(ip, ":"); colon != -1 {
		ip = ip[:colon]
	}

	return ip
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
