package server

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type supabaseClaims struct {
	Sub   string `json:"sub"`
	Email string `json:"email"`
	Role  string `json:"role"`
	Iat   int64  `json:"iat"`
	Exp   int64  `json:"exp"`
	Iss   string `json:"iss"`
}

type supabaseUser struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	CreatedAt string `json:"created_at"`
}

func (s *Server) supabaseVerifyToken(tokenStr string) (*supabaseUser, error) {
	parsed := jwt.MapClaims{}
	_, err := jwt.ParseWithClaims(tokenStr, parsed, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		secret := []byte(s.supabaseAuth.Supabase.ServiceKey)
		return secret, nil
	})
	if err != nil {
		return nil, fmt.Errorf("token verification failed: %w", err)
	}

	if !claimsValid(parsed) {
		return nil, fmt.Errorf("token validation failed")
	}

	email, _ := parsed["email"].(string)
	role, _ := parsed["role"].(string)
	if role == "" {
		role = "authenticated"
	}
	userId := fmt.Sprintf("%v", parsed["sub"])

	expVal, ok := parsed["exp"].(float64)
	if ok && time.Unix(int64(expVal), 0).Before(time.Now()) {
		return nil, fmt.Errorf("token expired")
	}

	return &supabaseUser{
		ID:    userId,
		Email: email,
		Role:  role,
	}, nil
}

func claimsValid(parsed jwt.MapClaims) bool {
	sub, ok := parsed["sub"].(string)
	if !ok || sub == "" {
		return false
	}
	exp, ok := parsed["exp"].(float64)
	if !ok {
		return false
	}
	if time.Unix(int64(exp), 0).Before(time.Now()) {
		return false
	}
	iss, ok := parsed["iss"].(string)
	if !ok || !strings.Contains(iss, "supabase.co") {
		return false
	}
	return true
}

func (s *Server) supabaseLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Token string `json:"token"`
	}
	if err := decode(r, &req); err != nil || req.Token == "" {
		writeErr(w, 400, "Invalid request format")
		return
	}

	user, err := s.supabaseVerifyToken(req.Token)
	if err != nil {
		writeErr(w, 401, "Invalid Supabase token: "+err.Error())
		return
	}

	tok, err := signJWT(s.jwtKey)
	if err != nil {
		writeErr(w, 500, "token generation failed")
		return
	}

	writeJSON(w, 200, map[string]any{
		"token": tok,
		"user": map[string]any{
			"id":    user.ID,
			"email": user.Email,
			"role":  user.Role,
		},
	})
}

func (s *Server) supabaseStatus(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]any{
		"supabase_auth_enabled": s.supabaseAuth.Supabase.URL != "",
		"supabase_url":          s.supabaseAuth.Supabase.URL,
	})
}
