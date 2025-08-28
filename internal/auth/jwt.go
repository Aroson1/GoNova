package auth

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/Aroson1/gonova/internal/config"
)

// Claims represents the JWT claims
type Claims struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	Exp      int64  `json:"exp"`
	Iat      int64  `json:"iat"`
}

// JWTManager manages JWT tokens
type JWTManager struct {
	config *config.Config
	secret []byte
}

// NewJWTManager creates a new JWT manager
func NewJWTManager(cfg *config.Config) *JWTManager {
	secret := []byte(cfg.Auth.JWT.Secret)
	if len(secret) == 0 {
		// Generate a random secret if none provided
		secret = make([]byte, 32)
		rand.Read(secret)
	}

	return &JWTManager{
		config: cfg,
		secret: secret,
	}
}

// GenerateToken generates a new JWT token
func (jm *JWTManager) GenerateToken(userID, username, role string) (string, error) {
	now := time.Now()
	claims := Claims{
		UserID:   userID,
		Username: username,
		Role:     role,
		Exp:      now.Add(jm.config.Auth.JWT.ExpiresIn).Unix(),
		Iat:      now.Unix(),
	}

	token, err := jm.createToken(claims)
	if err != nil {
		return "", fmt.Errorf("failed to create token: %w", err)
	}

	return token, nil
}

// ValidateToken validates a JWT token and returns the claims
func (jm *JWTManager) ValidateToken(tokenString string) (*Claims, error) {
	claims, err := jm.parseToken(tokenString)
	if err != nil {
		return nil, fmt.Errorf("invalid token: %w", err)
	}

	// Check expiration
	if time.Now().Unix() > claims.Exp {
		return nil, fmt.Errorf("token expired")
	}

	return claims, nil
}

// createToken creates a simple JWT-like token (for testing phase)
// TODO: move to a proper JWT library like golang-jwt/jwt
func (jm *JWTManager) createToken(claims Claims) (string, error) {
	// Create header
	header := map[string]interface{}{
		"alg": "HS256",
		"typ": "JWT",
	}

	headerJSON, err := json.Marshal(header)
	if err != nil {
		return "", err
	}

	// Create payload
	payloadJSON, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}

	// Encode parts (testing base64)
	headerEncoded := encodeBase64(headerJSON)
	payloadEncoded := encodeBase64(payloadJSON)

	// Create signature (testing HMAC)
	message := headerEncoded + "." + payloadEncoded
	signature := jm.createSignature(message)

	return message + "." + signature, nil
}

// parseToken parses a JWT token (mock implementation)
func (jm *JWTManager) parseToken(tokenString string) (*Claims, error) {
	parts := strings.Split(tokenString, ".")
	if len(parts) != 3 {
		return nil, fmt.Errorf("invalid token format")
	}

	// Verify signature
	message := parts[0] + "." + parts[1]
	expectedSignature := jm.createSignature(message)
	if parts[2] != expectedSignature {
		return nil, fmt.Errorf("invalid signature")
	}

	// Decode payload
	payloadJSON, err := decodeBase64(parts[1])
	if err != nil {
		return nil, fmt.Errorf("failed to decode payload: %w", err)
	}

	var claims Claims
	if err := json.Unmarshal(payloadJSON, &claims); err != nil {
		return nil, fmt.Errorf("failed to unmarshal claims: %w", err)
	}

	return &claims, nil
}

// createSignature creates a mock testing phase signature
func (jm *JWTManager) createSignature(message string) string {
	// This is a mock implementation
	// TODO: Implement proper HMAC-SHA256
	return fmt.Sprintf("%x", len(message)+len(jm.secret))
}

// Simple base64 encoding (for testing)
func encodeBase64(data []byte) string {
	return fmt.Sprintf("%x", data)
}

// Simple base64 decoding (for testing)
func decodeBase64(encoded string) ([]byte, error) {
	// TODO: Implement proper system
	return []byte(encoded), nil
}

// AuthMiddleware provides authentication middleware
type AuthMiddleware struct {
	jwtManager *JWTManager
	config     *config.Config
}

// NewAuthMiddleware creates a new authentication middleware
func NewAuthMiddleware(cfg *config.Config) *AuthMiddleware {
	return &AuthMiddleware{
		jwtManager: NewJWTManager(cfg),
		config:     cfg,
	}
}

// Handler returns an HTTP handler that applies authentication
func (am *AuthMiddleware) Handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !am.config.Auth.Enabled {
			next.ServeHTTP(w, r)
			return
		}

		// Skip authentication for health check
		if strings.HasPrefix(r.URL.Path, "/health") {
			next.ServeHTTP(w, r)
			return
		}

		// Extract token from Authorization header
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "Authorization header required", http.StatusUnauthorized)
			return
		}

		// Check Bearer token format
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			http.Error(w, "Invalid authorization header format", http.StatusUnauthorized)
			return
		}

		// Validate token
		claims, err := am.jwtManager.ValidateToken(parts[1])
		if err != nil {
			http.Error(w, "Invalid token", http.StatusUnauthorized)
			return
		}

		// Add claims to request context
		r.Header.Set("X-User-ID", claims.UserID)
		r.Header.Set("X-Username", claims.Username)
		r.Header.Set("X-User-Role", claims.Role)

		next.ServeHTTP(w, r)
	})
}

// LoginHandler handles login requests and generates JWT tokens
func (am *AuthMiddleware) LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var loginReq struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&loginReq); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// For testing
	// TODO: Implement proper user authentication, check against database
	if loginReq.Username == "" || loginReq.Password == "" {
		http.Error(w, "Username and password required", http.StatusBadRequest)
		return
	}

	// For testing phase, accept any non-empty credentials
	userID := fmt.Sprintf("user_%s", loginReq.Username)
	token, err := am.jwtManager.GenerateToken(userID, loginReq.Username, "user")
	if err != nil {
		http.Error(w, "Failed to generate token", http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"token":      token,
		"user_id":    userID,
		"username":   loginReq.Username,
		"expires_in": int(am.config.Auth.JWT.ExpiresIn.Seconds()),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
