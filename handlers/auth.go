package handlers

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

// AuthConfig holds authentication configuration
type AuthConfig struct {
	SecretKey     string
	TokenDuration time.Duration
	ValidTokens   map[string]TokenInfo
}

// TokenInfo represents token metadata
type TokenInfo struct {
	HostID    string    `json:"host_id"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
	IsValid   bool      `json:"is_valid"`
}

// TokenResponse represents the response for token operations
type TokenResponse struct {
	Token     string    `json:"token"`
	HostID    string    `json:"host_id"`
	ExpiresAt time.Time `json:"expires_at"`
	Message   string    `json:"message"`
}

var authConfig *AuthConfig

// InitAuth initializes the authentication system
func InitAuth() {
	secretKey := os.Getenv("JWT_SECRET")
	if secretKey == "" {
		secretKey = "dockscope-secret-key-change-in-production"
	}

	authConfig = &AuthConfig{
		SecretKey:     secretKey,
		TokenDuration: 24 * time.Hour, // 24 hours
		ValidTokens:   make(map[string]TokenInfo),
	}
}

// GenerateSecureToken generates a secure random token
func GenerateSecureToken(hostID string) (string, error) {
	// Generate 32 random bytes
	randomBytes := make([]byte, 32)
	if _, err := rand.Read(randomBytes); err != nil {
		return "", fmt.Errorf("failed to generate random bytes: %w", err)
	}

	// Encode to base64
	token := base64.URLEncoding.EncodeToString(randomBytes)

	// Create token info
	now := time.Now()
	tokenInfo := TokenInfo{
		HostID:    hostID,
		CreatedAt: now,
		ExpiresAt: now.Add(authConfig.TokenDuration),
		IsValid:   true,
	}

	// Store token info
	authConfig.ValidTokens[token] = tokenInfo

	return token, nil
}

// ValidateToken validates a bearer token
func ValidateToken(token string) (*TokenInfo, error) {
	// Remove "Bearer " prefix if present
	token = strings.TrimPrefix(token, "Bearer ")

	// Check if token exists
	tokenInfo, exists := authConfig.ValidTokens[token]
	if !exists {
		return nil, fmt.Errorf("token not found")
	}

	// Check if token is still valid
	if !tokenInfo.IsValid {
		return nil, fmt.Errorf("token is invalid")
	}

	// Check if token has expired
	if time.Now().After(tokenInfo.ExpiresAt) {
		// Remove expired token
		delete(authConfig.ValidTokens, token)
		return nil, fmt.Errorf("token has expired")
	}

	return &tokenInfo, nil
}

// ExtractTokenFromRequest extracts token from Authorization header
func ExtractTokenFromRequest(r *http.Request) (string, error) {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return "", fmt.Errorf("no authorization header")
	}

	if !strings.HasPrefix(authHeader, "Bearer ") {
		return "", fmt.Errorf("invalid authorization format")
	}

	token := strings.TrimPrefix(authHeader, "Bearer ")
	if token == "" {
		return "", fmt.Errorf("empty token")
	}

	return token, nil
}

// RequireAuth middleware for protecting endpoints
func RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, err := ExtractTokenFromRequest(r)
		if err != nil {
			http.Error(w, "Unauthorized: "+err.Error(), http.StatusUnauthorized)
			return
		}

		tokenInfo, err := ValidateToken(token)
		if err != nil {
			http.Error(w, "Unauthorized: "+err.Error(), http.StatusUnauthorized)
			return
		}

		// Add token info to request context for later use
		r.Header.Set("X-Host-ID", tokenInfo.HostID)
		next.ServeHTTP(w, r)
	}
}

// GenerateTokenHandler generates a new token for a host
func GenerateTokenHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var request struct {
		HostID string `json:"host_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if request.HostID == "" {
		http.Error(w, "Host ID is required", http.StatusBadRequest)
		return
	}

	token, err := GenerateSecureToken(request.HostID)
	if err != nil {
		http.Error(w, "Failed to generate token: "+err.Error(), http.StatusInternalServerError)
		return
	}

	tokenInfo := authConfig.ValidTokens[token]
	response := TokenResponse{
		Token:     token,
		HostID:    request.HostID,
		ExpiresAt: tokenInfo.ExpiresAt,
		Message:   "Token generated successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// ValidateTokenHandler validates a token
func ValidateTokenHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var request struct {
		Token string `json:"token"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	tokenInfo, err := ValidateToken(request.Token)
	if err != nil {
		http.Error(w, "Invalid token: "+err.Error(), http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"valid":     true,
		"host_id":   tokenInfo.HostID,
		"expires_at": tokenInfo.ExpiresAt,
	})
}

// ListTokensHandler lists all valid tokens (admin only)
func ListTokensHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Simple admin check (in production, use proper admin authentication)
	adminToken := os.Getenv("ADMIN_TOKEN")
	if adminToken == "" {
		adminToken = "admin-secret-token"
	}

	authHeader := r.Header.Get("Authorization")
	if authHeader != "Bearer "+adminToken {
		http.Error(w, "Admin access required", http.StatusForbidden)
		return
	}

	tokens := make(map[string]TokenInfo)
	for token, info := range authConfig.ValidTokens {
		if info.IsValid && time.Now().Before(info.ExpiresAt) {
			tokens[token] = info
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"tokens": tokens,
		"count":  len(tokens),
	})
}

// RevokeTokenHandler revokes a token
func RevokeTokenHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var request struct {
		Token string `json:"token"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if tokenInfo, exists := authConfig.ValidTokens[request.Token]; exists {
		tokenInfo.IsValid = false
		authConfig.ValidTokens[request.Token] = tokenInfo
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Token revoked successfully"))
	} else {
		http.Error(w, "Token not found", http.StatusNotFound)
	}
} 