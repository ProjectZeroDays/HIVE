// Package auth provides JWT-based authentication middleware for C2 endpoints.
package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"
)

// ErrInvalidToken is returned when a JWT token is malformed or invalid.
var ErrInvalidToken = errors.New("invalid token")

// ErrExpiredToken is returned when a JWT token has expired.
var ErrExpiredToken = errors.New("token expired")

// ErrMissingToken is returned when no Authorization header is present.
var ErrMissingToken = errors.New("missing authorization token")

// C2AuthMiddleware wraps an http.Handler and requires a valid JWT Bearer token.
type C2AuthMiddleware struct {
	next  http.Handler
	key   []byte
	log   *log.Logger
}

// NewC2AuthMiddleware creates middleware that validates HS256 JWT tokens.
// The jwtKey is the shared secret used to sign and verify tokens.
func NewC2AuthMiddleware(jwtKey []byte, next http.Handler) http.Handler {
	return &C2AuthMiddleware{
		next: next,
		key:  jwtKey,
		log:  log.New(log.Writer(), "[c2-auth] ", log.LstdFlags),
	}
}

// ServeHTTP validates the Bearer token and delegates to the next handler.
func (m *C2AuthMiddleware) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	tokenStr := extractBearerToken(r)
	if tokenStr == "" {
		m.log.Printf("Request missing bearer token from %s", r.RemoteAddr)
		writeJSONError(w, http.StatusUnauthorized, "missing authorization token")
		return
	}

	valid, err := ValidateToken(tokenStr, m.key)
	if err != nil || !valid {
		m.log.Printf("Invalid bearer token from %s: %v", r.RemoteAddr, err)
		writeJSONError(w, http.StatusUnauthorized, "invalid or expired token")
		return
	}

	m.next.ServeHTTP(w, r)
}

// ValidateToken verifies an HS256 JWT token and checks its expiration.
func ValidateToken(tokenStr string, key []byte) (bool, error) {
	parts := strings.Split(tokenStr, ".")
	if len(parts) != 3 {
		return false, ErrInvalidToken
	}

	// Decode header and payload
	headerJSON, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return false, ErrInvalidToken
	}
	var header map[string]interface{}
	if err := json.Unmarshal(headerJSON, &header); err != nil {
		return false, ErrInvalidToken
	}

	// Verify algorithm is HS256
	if alg, ok := header["alg"].(string); !ok || alg != "HS256" {
		return false, ErrInvalidToken
	}

	payloadJSON, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return false, ErrInvalidToken
	}
	var payload map[string]interface{}
	if err := json.Unmarshal(payloadJSON, &payload); err != nil {
		return false, ErrInvalidToken
	}

	// Check expiration
	if exp, ok := payload["exp"].(float64); ok {
		if time.Now().Unix() > int64(exp) {
			return false, ErrExpiredToken
		}
	}

	// Verify signature
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return false, ErrInvalidToken
	}

	signingInput := []byte(parts[0] + "." + parts[1])
	mac := hmac.New(sha256.New, key)
	mac.Write(signingInput)
	expectedSig := mac.Sum(nil)

	if !hmac.Equal(sig, expectedSig) {
		return false, ErrInvalidToken
	}

	return true, nil
}

// GenerateToken creates an HS256 JWT token with the given claims and expiry.
func GenerateToken(claims map[string]interface{}, key []byte, expiry time.Duration) (string, error) {
	header := map[string]interface{}{
		"alg": "HS256",
		"typ": "JWT",
	}
	headerB, err := json.Marshal(header)
	if err != nil {
		return "", err
	}

	payload := map[string]interface{}{
		"iat": time.Now().Unix(),
		"exp": time.Now().Add(expiry).Unix(),
	}
	for k, v := range claims {
		payload[k] = v
	}
	payloadB, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	signingInput := base64.RawURLEncoding.EncodeToString(headerB) + "." + base64.RawURLEncoding.EncodeToString(payloadB)
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(signingInput))
	sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))

	return signingInput + "." + sig, nil
}

// extractBearerToken extracts the token from the Authorization: Bearer header.
func extractBearerToken(r *http.Request) string {
	auth := r.Header.Get("Authorization")
	if auth == "" {
		return ""
	}
	parts := strings.SplitN(auth, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return ""
	}
	return parts[1]
}

// writeJSONError writes a JSON error response.
func writeJSONError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"error":   message,
		"status":  status,
		"success": false,
	})
}

// RequireAuth is a convenience middleware adapter for http.HandlerFunc.
func RequireAuth(jwtKey []byte, next http.HandlerFunc) http.HandlerFunc {
	m := NewC2AuthMiddleware(jwtKey, next)
	return m.ServeHTTP
}

// FormatTTL formats a time.Duration as a human-readable expiry for display.
func FormatTTL(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%ds", int(d.Seconds()))
	}
	if d < time.Hour {
		return fmt.Sprintf("%dm", int(d.Minutes()))
	}
	return fmt.Sprintf("%dh", int(d.Hours()))
}
