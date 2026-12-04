package server

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// =====================================================================
// Teams — collaborative groups that run campaigns together
// =====================================================================

type Team struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	OwnerID     int64     `json:"owner_id"`
	MemberCount int       `json:"member_count"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type TeamMember struct {
	UserID   int64     `json:"user_id"`
	Email    string    `json:"email"`
	Role     string    `json:"role"`
	JoinedAt time.Time `json:"joined_at"`
}

type Campaign struct {
	ID          int64     `json:"id"`
	TeamID      int64     `json:"team_id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Goal        string    `json:"goal"`
	Status      string    `json:"status"`
	OwnerID     int64     `json:"owner_id"`
	TaskCount   int       `json:"task_count"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CampaignTask struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Goal        string     `json:"goal"`
	Status      string     `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

type CampaignStats struct {
	TotalTasks    int `json:"total_tasks"`
	RunningTasks  int `json:"running_tasks"`
	DoneTasks     int `json:"done_tasks"`
	FailedTasks   int `json:"failed_tasks"`
	TotalFindings int `json:"total_findings"`
}

// =====================================================================
// GET /api/teams
// =====================================================================

func (s *Server) listTeams(w http.ResponseWriter, r *http.Request) {
	if s.m.pg == nil {
		writeErr(w, 503, "database unavailable")
		return
	}
	rows, err := s.m.pg.Query(`
		SELECT t.id, t.name, t.slug, t.owner_id, t.created_at, t.updated_at,
		       COUNT(u.id) AS member_count
		FROM teams t
		LEFT JOIN users u ON u.team_id = t.id
		GROUP BY t.id, t.name, t.slug, t.owner_id, t.created_at, t.updated_at
		ORDER BY t.created_at DESC
	`)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	defer rows.Close()

	var teams []Team
	for rows.Next() {
		var t Team
		if err := rows.Scan(&t.ID, &t.Name, &t.Slug, &t.OwnerID, &t.CreatedAt, &t.UpdatedAt, &t.MemberCount); err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		teams = append(teams, t)
	}
	if teams == nil {
		teams = []Team{}
	}
	writeJSON(w, 200, teams)
}

// =====================================================================
// POST /api/teams
// =====================================================================

func (s *Server) createTeam(w http.ResponseWriter, r *http.Request) {
	if s.m.pg == nil {
		writeErr(w, 503, "database unavailable")
		return
	}
	var req struct {
		Name string `json:"name"`
		Slug string `json:"slug"`
	}
	body := json.NewDecoder(r.Body)
	body.DisallowUnknownFields()
	if err := body.Decode(&req); err != nil {
		writeErr(w, 400, "invalid request body")
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Slug = strings.TrimSpace(req.Slug)
	if req.Name == "" {
		writeErr(w, 400, "name required")
		return
	}
	if req.Slug == "" {
		req.Slug = strings.ToLower(strings.ReplaceAll(req.Name, " ", "-"))
	}
	if !validSlug(req.Slug) {
		writeErr(w, 400, "slug must contain only lowercase letters, numbers, and hyphens")
		return
	}

	// The authenticated user becomes the owner; resolve their user id.
	ownerID, err := s.currentUserID(r)
	if err != nil {
		writeErr(w, 401, "authentication required")
		return
	}

	var teamID int64
	err = s.m.pg.QueryRow(`
		INSERT INTO teams (name, slug, owner_id)
		VALUES ($1, $2, $3)
		RETURNING id
	`, req.Name, req.Slug, ownerID).Scan(&teamID)
	if err != nil {
		if strings.Contains(err.Error(), "unique") {
			var existingID int64
			if lookupErr := s.m.pg.QueryRow(`SELECT id FROM teams WHERE slug=$1 AND owner_id=$2 AND name=$3`, req.Slug, ownerID, req.Name).Scan(&existingID); lookupErr == nil {
				_, _ = s.m.pg.Exec(`UPDATE users SET team_id=$2 WHERE id=$1`, ownerID, existingID)
				writeJSON(w, 201, map[string]any{"id": existingID, "created": false})
				return
			}
			writeErr(w, 409, "team slug already exists")
			return
		}
		writeErr(w, 500, err.Error())
		return
	}

	// Make the existing owner account a member of their own team. Creating a
	// synthetic user row is unnecessary and can collide with the seeded owner id.
	if _, err := s.m.pg.Exec(`UPDATE users SET team_id=$2 WHERE id=$1`, ownerID, teamID); err != nil {
		log.Printf("[teams] could not ensure owner user row: %v", err)
	}

	writeJSON(w, 201, map[string]any{"id": teamID, "created": true})
}

// =====================================================================
// GET /api/teams/{id}
// =====================================================================

func (s *Server) getTeam(w http.ResponseWriter, r *http.Request) {
	if s.m.pg == nil {
		writeErr(w, 503, "database unavailable")
		return
	}
	teamID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeErr(w, 400, "invalid team id")
		return
	}
	var t Team
	err = s.m.pg.QueryRow(`
		SELECT t.id, t.name, t.slug, t.owner_id, t.created_at, t.updated_at,
		       COUNT(u.id)
		FROM teams t
		LEFT JOIN users u ON u.team_id = t.id
		WHERE t.id = $1
		GROUP BY t.id, t.name, t.slug, t.owner_id, t.created_at, t.updated_at
	`, teamID).Scan(&t.ID, &t.Name, &t.Slug, &t.OwnerID, &t.CreatedAt, &t.UpdatedAt, &t.MemberCount)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeErr(w, 404, "team not found")
			return
		}
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, t)
}

// =====================================================================
// PATCH /api/teams/{id}
// =====================================================================

func (s *Server) updateTeam(w http.ResponseWriter, r *http.Request) {
	if s.m.pg == nil {
		writeErr(w, 503, "database unavailable")
		return
	}
	teamID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeErr(w, 400, "invalid team id")
		return
	}
	var req struct {
		Name string `json:"name,omitempty"`
		Slug string `json:"slug,omitempty"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.Name != "" {
		req.Name = strings.TrimSpace(req.Name)
		if req.Name == "" {
			writeErr(w, 400, "name must not be empty")
			return
		}
	}
	if req.Slug != "" {
		req.Slug = strings.TrimSpace(req.Slug)
		if !validSlug(req.Slug) {
			writeErr(w, 400, "slug must contain only lowercase letters, numbers, and hyphens")
			return
		}
	}

	ownerID, err := s.currentUserID(r)
	if err != nil {
		writeErr(w, 401, "authentication required")
		return
	}

	// Only the team owner may update.
	var existingOwner int64
	err = s.m.pg.QueryRow(`SELECT owner_id FROM teams WHERE id=$1`, teamID).Scan(&existingOwner)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeErr(w, 404, "team not found")
			return
		}
		writeErr(w, 500, err.Error())
		return
	}
	if existingOwner != ownerID {
		writeErr(w, 403, "only the team owner may update the team")
		return
	}

	updates := []string{}
	args := []any{teamID}
	argIdx := 2
	if req.Name != "" {
		updates = append(updates, fmt.Sprintf("name=$%d", argIdx))
		args = append(args, req.Name)
		argIdx++
	}
	if req.Slug != "" {
		updates = append(updates, fmt.Sprintf("slug=$%d", argIdx))
		args = append(args, req.Slug)
		argIdx++
	}
	if len(updates) == 0 {
		writeErr(w, 400, "no fields to update")
		return
	}
	updates = append(updates, fmt.Sprintf("updated_at=now()"))
	query := `UPDATE teams SET ` + strings.Join(updates, ", ") + ` WHERE id=$1`
	if _, err := s.m.pg.Exec(query, args...); err != nil {
		if strings.Contains(err.Error(), "unique") {
			writeErr(w, 409, "team slug already exists")
			return
		}
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"updated": true})
}

// =====================================================================
// DELETE /api/teams/{id}
// =====================================================================

func (s *Server) deleteTeam(w http.ResponseWriter, r *http.Request) {
	if s.m.pg == nil {
		writeErr(w, 503, "database unavailable")
		return
	}
	teamID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeErr(w, 400, "invalid team id")
		return
	}
	ownerID, err := s.currentUserID(r)
	if err != nil {
		writeErr(w, 401, "authentication required")
		return
	}
	var existingOwner int64
	err = s.m.pg.QueryRow(`SELECT owner_id FROM teams WHERE id=$1`, teamID).Scan(&existingOwner)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeErr(w, 404, "team not found")
			return
		}
		writeErr(w, 500, err.Error())
		return
	}
	if existingOwner != ownerID {
		writeErr(w, 403, "only the team owner may delete the team")
		return
	}
	if _, err := s.m.pg.Exec(`DELETE FROM teams WHERE id=$1`, teamID); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"deleted": true})
}

// =====================================================================
// GET /api/campaigns
// =====================================================================

func (s *Server) listCampaigns(w http.ResponseWriter, r *http.Request) {
	if s.m.pg == nil {
		writeErr(w, 503, "database unavailable")
		return
	}
	teamIDStr := r.URL.Query().Get("team_id")
	var query string
	var args []any
	if teamIDStr != "" {
		teamID, err := strconv.ParseInt(teamIDStr, 10, 64)
		if err != nil {
			writeErr(w, 400, "invalid team_id")
			return
		}
		query = `
			SELECT c.id, c.team_id, c.name, c.description, c.goal, c.status, c.owner_id, c.created_at, c.updated_at,
			       COUNT(ct.task_id)
			FROM campaigns c
			LEFT JOIN campaign_tasks ct ON ct.campaign_id = c.id
			WHERE c.team_id = $1
			GROUP BY c.id, c.team_id, c.name, c.description, c.goal, c.status, c.owner_id, c.created_at, c.updated_at
			ORDER BY c.created_at DESC
		`
		args = append(args, teamID)
	} else {
		query = `
			SELECT c.id, c.team_id, c.name, c.description, c.goal, c.status, c.owner_id, c.created_at, c.updated_at,
			       COUNT(ct.task_id)
			FROM campaigns c
			LEFT JOIN campaign_tasks ct ON ct.campaign_id = c.id
			GROUP BY c.id, c.team_id, c.name, c.description, c.goal, c.status, c.owner_id, c.created_at, c.updated_at
			ORDER BY c.created_at DESC
		`
	}
	rows, err := s.m.pg.Query(query, args...)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	defer rows.Close()

	var campaigns []Campaign
	for rows.Next() {
		var c Campaign
		if err := rows.Scan(&c.ID, &c.TeamID, &c.Name, &c.Description, &c.Goal, &c.Status, &c.OwnerID, &c.CreatedAt, &c.UpdatedAt, &c.TaskCount); err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		campaigns = append(campaigns, c)
	}
	if campaigns == nil {
		campaigns = []Campaign{}
	}
	writeJSON(w, 200, campaigns)
}

// =====================================================================
// POST /api/campaigns
// =====================================================================

func (s *Server) createCampaign(w http.ResponseWriter, r *http.Request) {
	if s.m.pg == nil {
		writeErr(w, 503, "database unavailable")
		return
	}
	var req struct {
		TeamID      int64  `json:"team_id"`
		Name        string `json:"name"`
		Description string `json:"description"`
		Goal        string `json:"goal"`
		Status      string `json:"status"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		writeErr(w, 400, "name required")
		return
	}
	if req.TeamID == 0 {
		writeErr(w, 400, "team_id required")
		return
	}
	status := strings.TrimSpace(req.Status)
	if status == "" {
		status = "active"
	}
	switch status {
	case "active", "paused", "completed", "archived":
	default:
		writeErr(w, 400, "invalid campaign status")
		return
	}

	ownerID, err := s.currentUserID(r)
	if err != nil {
		writeErr(w, 401, "authentication required")
		return
	}

	// Verify the user is a member of the team.
	var isMember bool
	err = s.m.pg.QueryRow(`SELECT EXISTS(SELECT 1 FROM users WHERE id=$1 AND team_id=$2)`, ownerID, req.TeamID).Scan(&isMember)
	if err != nil || !isMember {
		writeErr(w, 403, "you are not a member of this team")
		return
	}

	var campaignID int64
	err = s.m.pg.QueryRow(`
		INSERT INTO campaigns (team_id, name, description, goal, status, owner_id)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`, req.TeamID, req.Name, req.Description, req.Goal, status, ownerID).Scan(&campaignID)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 201, map[string]any{"id": campaignID, "created": true})
}

// =====================================================================
// GET /api/campaigns/{id}
// =====================================================================

func (s *Server) getCampaign(w http.ResponseWriter, r *http.Request) {
	if s.m.pg == nil {
		writeErr(w, 503, "database unavailable")
		return
	}
	campaignID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeErr(w, 400, "invalid campaign id")
		return
	}
	var c Campaign
	err = s.m.pg.QueryRow(`
		SELECT c.id, c.team_id, c.name, c.description, c.goal, c.status, c.owner_id, c.created_at, c.updated_at,
		       COUNT(ct.task_id)
		FROM campaigns c
		LEFT JOIN campaign_tasks ct ON ct.campaign_id = c.id
		WHERE c.id = $1
		GROUP BY c.id, c.team_id, c.name, c.description, c.goal, c.status, c.owner_id, c.created_at, c.updated_at
	`, campaignID).Scan(&c.ID, &c.TeamID, &c.Name, &c.Description, &c.Goal, &c.Status, &c.OwnerID, &c.CreatedAt, &c.UpdatedAt, &c.TaskCount)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeErr(w, 404, "campaign not found")
			return
		}
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, c)
}

// =====================================================================
// PATCH /api/campaigns/{id}
// =====================================================================

func (s *Server) updateCampaign(w http.ResponseWriter, r *http.Request) {
	if s.m.pg == nil {
		writeErr(w, 503, "database unavailable")
		return
	}
	campaignID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeErr(w, 400, "invalid campaign id")
		return
	}
	var req struct {
		Name        string `json:"name,omitempty"`
		Description string `json:"description,omitempty"`
		Goal        string `json:"goal,omitempty"`
		Status      string `json:"status,omitempty"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}

	ownerID, err := s.currentUserID(r)
	if err != nil {
		writeErr(w, 401, "authentication required")
		return
	}
	var existingOwner int64
	err = s.m.pg.QueryRow(`SELECT owner_id FROM campaigns WHERE id=$1`, campaignID).Scan(&existingOwner)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeErr(w, 404, "campaign not found")
			return
		}
		writeErr(w, 500, err.Error())
		return
	}
	if existingOwner != ownerID {
		writeErr(w, 403, "only the campaign owner may update it")
		return
	}

	validStatus := map[string]bool{"active": true, "paused": true, "completed": true, "archived": true}
	if req.Status != "" && !validStatus[req.Status] {
		writeErr(w, 400, "invalid status")
		return
	}

	updates := []string{}
	args := []any{campaignID}
	argIdx := 2
	if req.Name != "" {
		updates = append(updates, fmt.Sprintf("name=$%d", argIdx))
		args = append(args, strings.TrimSpace(req.Name))
		argIdx++
	}
	if req.Description != "" {
		updates = append(updates, fmt.Sprintf("description=$%d", argIdx))
		args = append(args, req.Description)
		argIdx++
	}
	if req.Goal != "" {
		updates = append(updates, fmt.Sprintf("goal=$%d", argIdx))
		args = append(args, req.Goal)
		argIdx++
	}
	if req.Status != "" {
		updates = append(updates, fmt.Sprintf("status=$%d", argIdx))
		args = append(args, req.Status)
		argIdx++
	}
	if len(updates) == 0 {
		writeErr(w, 400, "no fields to update")
		return
	}
	updates = append(updates, fmt.Sprintf("updated_at=now()"))
	query := `UPDATE campaigns SET ` + strings.Join(updates, ", ") + ` WHERE id=$1`
	if _, err := s.m.pg.Exec(query, args...); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"updated": true})
}

// =====================================================================
// DELETE /api/campaigns/{id}
// =====================================================================

func (s *Server) deleteCampaign(w http.ResponseWriter, r *http.Request) {
	if s.m.pg == nil {
		writeErr(w, 503, "database unavailable")
		return
	}
	campaignID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeErr(w, 400, "invalid campaign id")
		return
	}
	ownerID, err := s.currentUserID(r)
	if err != nil {
		writeErr(w, 401, "authentication required")
		return
	}
	var existingOwner int64
	err = s.m.pg.QueryRow(`SELECT owner_id FROM campaigns WHERE id=$1`, campaignID).Scan(&existingOwner)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeErr(w, 404, "campaign not found")
			return
		}
		writeErr(w, 500, err.Error())
		return
	}
	if existingOwner != ownerID {
		writeErr(w, 403, "only the campaign owner may delete it")
		return
	}
	if _, err := s.m.pg.Exec(`DELETE FROM campaigns WHERE id=$1`, campaignID); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"deleted": true})
}

// =====================================================================
// GET /api/campaigns/{id}/members
// =====================================================================

func (s *Server) listCampaignMembers(w http.ResponseWriter, r *http.Request) {
	if s.m.pg == nil {
		writeErr(w, 503, "database unavailable")
		return
	}
	campaignID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeErr(w, 400, "invalid campaign id")
		return
	}
	rows, err := s.m.pg.Query(`
		SELECT u.id, u.email, u.role, u.created_at
		FROM campaign_members cm
		JOIN users u ON u.id = cm.user_id
		WHERE cm.campaign_id = $1
		ORDER BY u.created_at
	`, campaignID)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	defer rows.Close()

	var members []TeamMember
	for rows.Next() {
		var m TeamMember
		if err := rows.Scan(&m.UserID, &m.Email, &m.Role, &m.JoinedAt); err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		members = append(members, m)
	}
	if members == nil {
		members = []TeamMember{}
	}
	writeJSON(w, 200, members)
}

// =====================================================================
// POST /api/campaigns/{id}/members
// =====================================================================

func (s *Server) addCampaignMember(w http.ResponseWriter, r *http.Request) {
	if s.m.pg == nil {
		writeErr(w, 503, "database unavailable")
		return
	}
	campaignID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeErr(w, 400, "invalid campaign id")
		return
	}
	var req struct {
		Email string `json:"email"`
		Role  string `json:"role"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	req.Email = strings.TrimSpace(req.Email)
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

	ownerID, err := s.currentUserID(r)
	if err != nil {
		writeErr(w, 401, "authentication required")
		return
	}
	var campaignOwner int64
	err = s.m.pg.QueryRow(`SELECT owner_id FROM campaigns WHERE id=$1`, campaignID).Scan(&campaignOwner)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeErr(w, 404, "campaign not found")
			return
		}
		writeErr(w, 500, err.Error())
		return
	}
	if campaignOwner != ownerID {
		writeErr(w, 403, "only the campaign owner may add members")
		return
	}

	// Find or create the user by email.
	var userID int64
	err = s.m.pg.QueryRow(`SELECT id FROM users WHERE email=$1`, req.Email).Scan(&userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			err = s.m.pg.QueryRow(`
				INSERT INTO users (email, password_hash, role)
				VALUES ($1, '', 'member')
				RETURNING id
			`, req.Email).Scan(&userID)
			if err != nil {
				writeErr(w, 500, err.Error())
				return
			}
		} else {
			writeErr(w, 500, err.Error())
			return
		}
	}

	if _, err := s.m.pg.Exec(`
		INSERT INTO campaign_members (campaign_id, user_id, role)
		VALUES ($1, $2, $3)
		ON CONFLICT (campaign_id, user_id) DO UPDATE SET role=$3
	`, campaignID, userID, req.Role); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 201, map[string]any{"added": true})
}

// =====================================================================
// GET /api/campaigns/{id}/tasks
// =====================================================================

func (s *Server) listCampaignTasks(w http.ResponseWriter, r *http.Request) {
	if s.m.pg == nil {
		writeErr(w, 503, "database unavailable")
		return
	}
	campaignID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeErr(w, 400, "invalid campaign id")
		return
	}
	rows, err := s.m.pg.Query(`
		SELECT t.id::text, t.name, t.goal, t.status, t.created_at, t.completed_at
		FROM campaign_tasks ct
		JOIN tasks t ON t.id = ct.task_id
		WHERE ct.campaign_id = $1
		ORDER BY t.created_at DESC
	`, campaignID)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	defer rows.Close()

	var tasks []CampaignTask
	for rows.Next() {
		var t CampaignTask
		var completedAt sql.NullTime
		if err := rows.Scan(&t.ID, &t.Name, &t.Goal, &t.Status, &t.CreatedAt, &completedAt); err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		if completedAt.Valid {
			t.CompletedAt = &completedAt.Time
		}
		tasks = append(tasks, t)
	}
	if tasks == nil {
		tasks = []CampaignTask{}
	}
	writeJSON(w, 200, tasks)
}

// =====================================================================
// POST /api/campaigns/{id}/tasks
// =====================================================================

func (s *Server) addCampaignTask(w http.ResponseWriter, r *http.Request) {
	if s.m.pg == nil {
		writeErr(w, 503, "database unavailable")
		return
	}
	campaignID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeErr(w, 400, "invalid campaign id")
		return
	}
	var req struct {
		TaskID json.RawMessage `json:"task_id"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	if len(req.TaskID) == 0 {
		writeErr(w, 400, "task_id required")
		return
	}
	var taskID int64
	if err := json.Unmarshal(req.TaskID, &taskID); err != nil {
		var taskIDText string
		if err2 := json.Unmarshal(req.TaskID, &taskIDText); err2 != nil {
			writeErr(w, 400, "invalid task_id")
			return
		}
		taskID, err = strconv.ParseInt(taskIDText, 10, 64)
		if err != nil {
			writeErr(w, 400, "invalid task_id")
			return
		}
	}
	if taskID == 0 {
		writeErr(w, 400, "task_id required")
		return
	}

	ownerID, err := s.currentUserID(r)
	if err != nil {
		writeErr(w, 401, "authentication required")
		return
	}
	var campaignOwner int64
	err = s.m.pg.QueryRow(`SELECT owner_id FROM campaigns WHERE id=$1`, campaignID).Scan(&campaignOwner)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeErr(w, 404, "campaign not found")
			return
		}
		writeErr(w, 500, err.Error())
		return
	}
	if campaignOwner != ownerID {
		writeErr(w, 403, "only the campaign owner may add tasks")
		return
	}

	// Verify the task exists.
	var exists bool
	err = s.m.pg.QueryRow(`SELECT EXISTS(SELECT 1 FROM tasks WHERE id=$1)`, taskID).Scan(&exists)
	if err != nil || !exists {
		writeErr(w, 404, "task not found")
		return
	}

	if _, err := s.m.pg.Exec(`
		INSERT INTO campaign_tasks (campaign_id, task_id)
		VALUES ($1, $2)
		ON CONFLICT DO NOTHING
	`, campaignID, taskID); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 201, map[string]any{"added": true})
}

// =====================================================================
// GET /api/campaigns/{id}/stats
// =====================================================================

func (s *Server) getCampaignStats(w http.ResponseWriter, r *http.Request) {
	if s.m.pg == nil {
		writeErr(w, 503, "database unavailable")
		return
	}
	campaignID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeErr(w, 400, "invalid campaign id")
		return
	}
	var stats CampaignStats
	err = s.m.pg.QueryRow(`
		SELECT
			COUNT(t.id),
			COUNT(*) FILTER (WHERE t.status='running'),
			COUNT(*) FILTER (WHERE t.status='done'),
			COUNT(*) FILTER (WHERE t.status='failed')
		FROM campaign_tasks ct
		JOIN tasks t ON t.id = ct.task_id
		WHERE ct.campaign_id = $1
	`, campaignID).Scan(&stats.TotalTasks, &stats.RunningTasks, &stats.DoneTasks, &stats.FailedTasks)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	_ = s.m.pg.QueryRow(`
		SELECT COUNT(*)
		FROM campaign_tasks ct
		JOIN findings f ON f.task_id = ct.task_id
		WHERE ct.campaign_id = $1
	`, campaignID).Scan(&stats.TotalFindings)
	writeJSON(w, 200, stats)
}

// =====================================================================
// helpers
// =====================================================================

func validSlug(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if !((c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-') {
			return false
		}
	}
	return true
}

func validRole(role string) bool {
	switch role {
	case "owner", "admin", "member", "viewer":
		return true
	}
	return false
}

func decodeJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	body := json.NewDecoder(r.Body)
	body.DisallowUnknownFields()
	if err := body.Decode(v); err != nil {
		writeErr(w, 400, "invalid request body")
		return false
	}
	return true
}

// currentUserID resolves the authenticated user's id from the JWT.
// HIVE uses single-user auth (sub="HIVE"), so any valid token maps to user id 1.
func (s *Server) currentUserID(r *http.Request) (int64, error) {
	tokenStr := extractToken(r)
	if tokenStr == "" {
		return 0, errors.New("no token")
	}
	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (any, error) {
		return s.jwtKey, nil
	})
	if err != nil || !token.Valid {
		return 0, errors.New("invalid token")
	}
	return 1, nil
}
