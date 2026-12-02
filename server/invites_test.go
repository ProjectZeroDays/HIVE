package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestInviteCreateAndAccept(t *testing.T) {
	m, err := NewManager(t.TempDir(), "")
	if err != nil {
		t.Skipf("postgres unavailable (%v)", err)
	}
	defer m.Close()

	// Create admin user
	if _, err := m.pg.Exec(`
		INSERT INTO users (id, email, password_hash, role)
		VALUES (1, 'admin@hive.local', '', 'owner')
		ON CONFLICT (id) DO NOTHING
	`); err != nil {
		t.Fatal(err)
	}

	s := &Server{m: m, jwtKey: []byte("test-key-32-bytes-long!!!")}

	// Create a team
	req, err := authReq(http.MethodPost, "/api/teams", map[string]any{
		"name": "Test Team",
		"slug": "test-team",
	}, s.jwtKey)
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	s.createTeam(rec, req)
	var teamResp struct {
		ID int64 `json:"id"`
	}
	json.Unmarshal(rec.Body.Bytes(), &teamResp)
	teamID := teamResp.ID

	// Create an invite as admin
	req, err = authReq(http.MethodPost, "/api/invites", map[string]any{
		"email":    "member@hive.local",
		"role":     "member",
		"team_id":  teamID,
	}, s.jwtKey)
	if err != nil {
		t.Fatal(err)
	}
	rec = httptest.NewRecorder()
	s.createInvite(rec, req)
	if rec.Code != 201 {
		t.Fatalf("create invite status=%d body=%s", rec.Code, rec.Body.String())
	}
	var inviteResp struct {
		ID    int64  `json:"id"`
		Token string `json:"token"`
	}
	json.Unmarshal(rec.Body.Bytes(), &inviteResp)
	if inviteResp.Token == "" {
		t.Fatal("no invite token returned")
	}

	// List invites
	req, err = authReq(http.MethodGet, "/api/invites", nil, s.jwtKey)
	if err != nil {
		t.Fatal(err)
	}
	rec = httptest.NewRecorder()
	s.listInvites(rec, req)
	if rec.Code != 200 {
		t.Fatalf("list invites status=%d body=%s", rec.Code, rec.Body.String())
	}

	// Accept the invite
	req, err = authReq(http.MethodPost, "/api/invites/accept", map[string]any{
		"token":    inviteResp.Token,
		"email":    "member@hive.local",
		"password": "SecurePass123!",
	}, s.jwtKey)
	if err != nil {
		t.Fatal(err)
	}
	rec = httptest.NewRecorder()
	s.acceptInvite(rec, req)
	if rec.Code != 200 {
		t.Fatalf("accept invite status=%d body=%s", rec.Code, rec.Body.String())
	}

	// Try to use the same invite again (should fail - one-time use)
	req, err = authReq(http.MethodPost, "/api/invites/accept", map[string]any{
		"token":    inviteResp.Token,
		"email":    "member@hive.local",
		"password": "SecurePass123!",
	}, s.jwtKey)
	if err != nil {
		t.Fatal(err)
	}
	rec = httptest.NewRecorder()
	s.acceptInvite(rec, req)
	if rec.Code != 403 {
		t.Fatalf("expected 403 for reused invite, got %d", rec.Code)
	}
}

func TestInviteExpiry(t *testing.T) {
	m, err := NewManager(t.TempDir(), "")
	if err != nil {
		t.Skipf("postgres unavailable (%v)", err)
	}
	defer m.Close()

	if _, err := m.pg.Exec(`
		INSERT INTO users (id, email, password_hash, role)
		VALUES (1, 'admin@hive.local', '', 'owner')
		ON CONFLICT (id) DO NOTHING
	`); err != nil {
		t.Fatal(err)
	}

	s := &Server{m: m, jwtKey: []byte("test-key-32-bytes-long!!!")}

	// Create an invite with a manually expired token
	if _, err := m.pg.Exec(`
		INSERT INTO invites (email, token, role, expires_at, created_by)
		VALUES ('expired@hive.local', 'expired-token-123', 'member', $1, 1)
	`, time.Now().Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}

	// Try to accept expired invite
	req, err := authReq(http.MethodPost, "/api/invites/accept", map[string]any{
		"token":    "expired-token-123",
		"email":    "expired@hive.local",
		"password": "SecurePass123!",
	}, s.jwtKey)
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	s.acceptInvite(rec, req)
	if rec.Code != 403 {
		t.Fatalf("expected 403 for expired invite, got %d", rec.Code)
	}
}

func TestInviteUnauthorized(t *testing.T) {
	m, err := NewManager(t.TempDir(), "")
	if err != nil {
		t.Skipf("postgres unavailable (%v)", err)
	}
	defer m.Close()

	if _, err := m.pg.Exec(`
		INSERT INTO users (id, email, password_hash, role)
		VALUES (1, 'admin@hive.local', '', 'owner')
		ON CONFLICT (id) DO NOTHING
	`); err != nil {
		t.Fatal(err)
	}

	s := &Server{m: m, jwtKey: []byte("test-key-32-bytes-long!!!")}

	// Create invite without auth
	req := httptest.NewRequest(http.MethodPost, "/api/invites", nil)
	rec := httptest.NewRecorder()
	s.createInvite(rec, req)
	if rec.Code != 401 {
		t.Fatalf("expected 401 without auth, got %d", rec.Code)
	}
}
