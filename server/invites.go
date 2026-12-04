package server

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// =====================================================================
// Invite System — admin-signed, single-use, 24-hour expiry
// No signup screen: all access via admin invite only
// =====================================================================

type Invite struct {
	ID         int64      `json:"id"`
	Email      string     `json:"email"`
	Token      string     `json:"token,omitempty"`
	Role       string     `json:"role"`
	ExpiresAt  time.Time  `json:"expires_at"`
	UsedAt     *time.Time `json:"used_at,omitempty"`
	UsedBy     *int64     `json:"used_by,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
	CreatedBy  int64      `json:"created_by"`
	CampaignID *int64     `json:"campaign_id,omitempty"`
	TeamID     *int64     `json:"team_id,omitempty"`
	Used       bool       `json:"used"`
}

type InviteCreateRequest struct {
	Email      string `json:"email"`
	Role       string `json:"role"`
	CampaignID *int64 `json:"campaign_id,omitempty"`
	TeamID     *int64 `json:"team_id,omitempty"`
}

type InviteAcceptRequest struct {
	Token    string `json:"token"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

// generateInviteToken creates a cryptographically random invite token.
func generateInviteToken() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		log.Printf("[invite] token generation error: %v", err)
		return ""
	}
	return hex.EncodeToString(b)
}

// bcryptHash hashes a password with bcrypt.
func bcryptHash(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	return string(bytes), err
}

// =====================================================================
// GET /api/invites — list invites (admin only)
// =====================================================================

func (s *Server) listInvites(w http.ResponseWriter, r *http.Request) {
	if s.m.pg == nil {
		writeErr(w, 503, "database unavailable")
		return
	}
	userID, err := s.currentUserID(r)
	if err != nil {
		writeErr(w, 401, "authentication required")
		return
	}
	var role string
	err = s.m.pg.QueryRow(`SELECT role FROM users WHERE id=$1`, userID).Scan(&role)
	if err != nil || role != "owner" && role != "admin" {
		writeErr(w, 403, "admin access required")
		return
	}
	rows, err := s.m.pg.Query(`
		SELECT i.id, i.email, i.token, i.role, i.expires_at, i.used_at, i.used_by,
		       i.created_at, i.created_by, i.campaign_id, i.team_id
		FROM invites i
		ORDER BY i.created_at DESC
	`)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	defer rows.Close()
	var invites []Invite
	for rows.Next() {
		var inv Invite
		var usedAt sql.NullTime
		var usedBy sql.NullInt64
		if err := rows.Scan(&inv.ID, &inv.Email, &inv.Token, &inv.Role, &inv.ExpiresAt,
			&usedAt, &usedBy, &inv.CreatedAt, &inv.CreatedBy, &inv.CampaignID, &inv.TeamID); err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		inv.Used = usedAt.Valid
		if usedAt.Valid {
			inv.UsedAt = &usedAt.Time
		}
		if usedBy.Valid {
			inv.UsedBy = &usedBy.Int64
		}
		invites = append(invites, inv)
	}
	if invites == nil {
		invites = []Invite{}
	}
	writeJSON(w, 200, invites)
}

// =====================================================================
// POST /api/invites — create an invite (admin only)
// =====================================================================

func (s *Server) createInvite(w http.ResponseWriter, r *http.Request) {
	if s.m.pg == nil {
		writeErr(w, 503, "database unavailable")
		return
	}
	userID, err := s.currentUserID(r)
	if err != nil {
		writeErr(w, 401, "authentication required")
		return
	}
	var role string
	err = s.m.pg.QueryRow(`SELECT role FROM users WHERE id=$1`, userID).Scan(&role)
	if err != nil || (role != "owner" && role != "admin") {
		writeErr(w, 403, "admin access required")
		return
	}
	var req InviteCreateRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.Email == "" {
		writeErr(w, 400, "email required")
		return
	}
	if req.Role == "" {
		req.Role = "member"
	}
	if !validRole(req.Role) {
		writeErr(w, 400, "invalid role")
		return
	}
	token := generateInviteToken()
	if token == "" {
		writeErr(w, 500, "token generation failed")
		return
	}
	expiresAt := time.Now().Add(24 * time.Hour)
	var campaignID, teamID interface{}
	if req.CampaignID != nil {
		campaignID = *req.CampaignID
	}
	if req.TeamID != nil {
		teamID = *req.TeamID
	}
	var inv Invite
	err = s.m.pg.QueryRow(`
		INSERT INTO invites (email, token, role, expires_at, created_by, campaign_id, team_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, email, token, role, expires_at, created_by, campaign_id, team_id
	`, req.Email, token, req.Role, expiresAt, userID, campaignID, teamID).Scan(
		&inv.ID, &inv.Email, &inv.Token, &inv.Role, &inv.ExpiresAt,
		&inv.CreatedBy, &inv.CampaignID, &inv.TeamID,
	)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	inv.CreatedAt = time.Now() // approximate
	writeJSON(w, 201, inv)
}

// =====================================================================
// POST /api/invites/accept — accept an invite (no signup screen)
// =====================================================================

func (s *Server) acceptInvite(w http.ResponseWriter, r *http.Request) {
	if s.m.pg == nil {
		writeErr(w, 503, "database unavailable")
		return
	}
	var req InviteAcceptRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.Token == "" {
		writeErr(w, 400, "token required")
		return
	}
	if req.Email == "" {
		writeErr(w, 400, "email required")
		return
	}
	if req.Password == "" {
		writeErr(w, 400, "password required")
		return
	}
	var inv Invite
	var usedAt sql.NullTime
	var usedBy sql.NullInt64
	err := s.m.pg.QueryRow(`
		SELECT i.id, i.email, i.token, i.role, i.expires_at, i.used_at, i.used_by,
		       i.created_at, i.created_by, i.campaign_id, i.team_id
		FROM invites i
		WHERE i.token = $1 AND i.email = $2
	`, req.Token, req.Email).Scan(&inv.ID, &inv.Email, &inv.Token, &inv.Role, &inv.ExpiresAt,
		&usedAt, &usedBy, &inv.CreatedAt, &inv.CreatedBy, &inv.CampaignID, &inv.TeamID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeErr(w, 404, "invite not found")
			return
		}
		writeErr(w, 500, err.Error())
		return
	}
	inv.Used = usedAt.Valid
	if usedAt.Valid {
		inv.UsedAt = &usedAt.Time
	}
	if usedBy.Valid {
		inv.UsedBy = &usedBy.Int64
	}
	if inv.Used {
		writeErr(w, 403, "invite already used")
		return
	}
	if time.Now().After(inv.ExpiresAt) {
		writeErr(w, 403, "invite expired")
		return
	}
	hash, err := bcryptHash(req.Password)
	if err != nil {
		writeErr(w, 500, "password hashing failed")
		return
	}
	var userID int64
	err = s.m.pg.QueryRow(`
		INSERT INTO users (id, email, password_hash, role, team_id)
		VALUES ((SELECT COALESCE(MAX(id), 0) + 1 FROM users), $1, $2, $3, $4)
		ON CONFLICT (email) DO UPDATE SET password_hash = $2, role = $3, team_id = $4
		RETURNING id
	`, inv.Email, hash, inv.Role, inv.TeamID).Scan(&userID)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	now := time.Now()
	_, err = s.m.pg.Exec(`
		UPDATE invites SET used_at = $1, used_by = $2 WHERE id = $3
	`, now, userID, inv.ID)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	if inv.CampaignID != nil {
		_, _ = s.m.pg.Exec(`
			INSERT INTO campaign_members (campaign_id, user_id, role)
			VALUES ($1, $2, $3)
			ON CONFLICT (campaign_id, user_id) DO UPDATE SET role = $3
		`, *inv.CampaignID, userID, inv.Role)
	}
	writeJSON(w, 200, map[string]any{
		"user_id": userID,
		"role":    inv.Role,
		"message": "Invite accepted successfully",
	})
}

// =====================================================================
// DELETE /api/invites/{id} — revoke an invite (admin only)
// =====================================================================

func (s *Server) revokeInvite(w http.ResponseWriter, r *http.Request) {
	if s.m.pg == nil {
		writeErr(w, 503, "database unavailable")
		return
	}
	inviteID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeErr(w, 400, "invalid invite id")
		return
	}
	userID, err := s.currentUserID(r)
	if err != nil {
		writeErr(w, 401, "authentication required")
		return
	}
	var creator int64
	err = s.m.pg.QueryRow(`SELECT created_by FROM invites WHERE id=$1`, inviteID).Scan(&creator)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeErr(w, 404, "invite not found")
			return
		}
		writeErr(w, 500, err.Error())
		return
	}
	if creator != userID {
		writeErr(w, 403, "only the invite creator can revoke it")
		return
	}
	if _, err := s.m.pg.Exec(`DELETE FROM invites WHERE id=$1`, inviteID); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"deleted": true})
}
