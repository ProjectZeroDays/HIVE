package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ProjectZeroDays/edg-hive/db"
)

func authReq(method, path string, body any, jwtKey []byte) (*http.Request, error) {
	var rbody *bytes.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		rbody = bytes.NewReader(data)
	} else {
		rbody = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, rbody)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	tok, err := signJWT(jwtKey)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+tok)
	return req, nil
}

func TestTeamCRUD(t *testing.T) {
	m, err := NewManager(t.TempDir(), "")
	if err != nil {
		t.Skipf("postgres unavailable (%v)", err)
	}
	defer m.Close()

	// Ensure user id 1 exists for the auth mapping.
	if _, err := m.pg.Exec(`
		INSERT INTO users (id, email, password_hash, role)
		VALUES (1, 'admin@hive.local', '', 'owner')
		ON CONFLICT (id) DO NOTHING
	`); err != nil {
		t.Fatal(err)
	}

	s := &Server{m: m, jwtKey: []byte("test-key-32-bytes-long!!!")}

	// Create a team.
	req, err := authReq(http.MethodPost, "/api/teams", map[string]any{
		"name":  "Red Team",
		"slug":  "red-team",
	}, s.jwtKey)
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	s.createTeam(rec, req)
	if rec.Code != 201 {
		t.Fatalf("create team status=%d body=%s", rec.Code, rec.Body.String())
	}
	var created struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.ID == 0 {
		t.Fatal("no team id returned")
	}

	// List teams.
	req, err = authReq(http.MethodGet, "/api/teams", nil, s.jwtKey)
	if err != nil {
		t.Fatal(err)
	}
	rec = httptest.NewRecorder()
	s.listTeams(rec, req)
	if rec.Code != 200 {
		t.Fatalf("list teams status=%d body=%s", rec.Code, rec.Body.String())
	}
	var teams []Team
	if err := json.Unmarshal(rec.Body.Bytes(), &teams); err != nil {
		t.Fatal(err)
	}
	if len(teams) == 0 {
		t.Fatal("no teams returned")
	}

	// Get the team.
	req, err = authReq(http.MethodGet, fmt.Sprintf("/api/teams/%d", created.ID), nil, s.jwtKey)
	if err != nil {
		t.Fatal(err)
	}
	req.SetPathValue("id", fmt.Sprintf("%d", created.ID))
	rec = httptest.NewRecorder()
	s.getTeam(rec, req)
	if rec.Code != 200 {
		t.Fatalf("get team status=%d body=%s", rec.Code, rec.Body.String())
	}
	var team Team
	if err := json.Unmarshal(rec.Body.Bytes(), &team); err != nil {
		t.Fatal(err)
	}
	if team.Name != "Red Team" || team.Slug != "red-team" {
		t.Fatalf("unexpected team: %+v", team)
	}

	// Update the team.
	req, err = authReq(http.MethodPatch, fmt.Sprintf("/api/teams/%d", created.ID), map[string]any{
		"name": "Blue Team",
	}, s.jwtKey)
	if err != nil {
		t.Fatal(err)
	}
	req.SetPathValue("id", fmt.Sprintf("%d", created.ID))
	rec = httptest.NewRecorder()
	s.updateTeam(rec, req)
	if rec.Code != 200 {
		t.Fatalf("update team status=%d body=%s", rec.Code, rec.Body.String())
	}

	// Delete the team.
	req, err = authReq(http.MethodDelete, fmt.Sprintf("/api/teams/%d", created.ID), nil, s.jwtKey)
	if err != nil {
		t.Fatal(err)
	}
	req.SetPathValue("id", fmt.Sprintf("%d", created.ID))
	rec = httptest.NewRecorder()
	s.deleteTeam(rec, req)
	if rec.Code != 200 {
		t.Fatalf("delete team status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestCampaignCRUD(t *testing.T) {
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

	// Create a team first.
	req, err := authReq(http.MethodPost, "/api/teams", map[string]any{
		"name": "Red Team",
		"slug": "red-team",
	}, s.jwtKey)
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	s.createTeam(rec, req)
	if rec.Code != 201 {
		t.Fatalf("create team status=%d body=%s", rec.Code, rec.Body.String())
	}
	var created struct {
		ID int64 `json:"id"`
	}
	json.Unmarshal(rec.Body.Bytes(), &created)
	teamID := created.ID

	// Create a campaign.
	req, err = authReq(http.MethodPost, "/api/campaigns", map[string]any{
		"team_id":   teamID,
		"name":      "Q3 External Pentest",
		"goal":      "Map and test the external attack surface",
		"status":    "active",
	}, s.jwtKey)
	if err != nil {
		t.Fatal(err)
	}
	rec = httptest.NewRecorder()
	s.createCampaign(rec, req)
	if rec.Code != 201 {
		t.Fatalf("create campaign status=%d body=%s", rec.Code, rec.Body.String())
	}
	var campCreated struct {
		ID int64 `json:"id"`
	}
	json.Unmarshal(rec.Body.Bytes(), &campCreated)
	campaignID := campCreated.ID
	if campaignID == 0 {
		t.Fatal("no campaign id returned")
	}

	// List campaigns.
	req, err = authReq(http.MethodGet, "/api/campaigns?team_id="+fmt.Sprintf("%d", teamID), nil, s.jwtKey)
	if err != nil {
		t.Fatal(err)
	}
	rec = httptest.NewRecorder()
	s.listCampaigns(rec, req)
	if rec.Code != 200 {
		t.Fatalf("list campaigns status=%d body=%s", rec.Code, rec.Body.String())
	}
	var campaigns []Campaign
	json.Unmarshal(rec.Body.Bytes(), &campaigns)
	if len(campaigns) == 0 {
		t.Fatal("no campaigns returned")
	}

	// Get the campaign.
	req, err = authReq(http.MethodGet, fmt.Sprintf("/api/campaigns/%d", campaignID), nil, s.jwtKey)
	if err != nil {
		t.Fatal(err)
	}
	req.SetPathValue("id", fmt.Sprintf("%d", campaignID))
	rec = httptest.NewRecorder()
	s.getCampaign(rec, req)
	if rec.Code != 200 {
		t.Fatalf("get campaign status=%d body=%s", rec.Code, rec.Body.String())
	}
	var c Campaign
	json.Unmarshal(rec.Body.Bytes(), &c)
	if c.Name != "Q3 External Pentest" {
		t.Fatalf("unexpected campaign: %+v", c)
	}

	// Update the campaign.
	req, err = authReq(http.MethodPatch, fmt.Sprintf("/api/campaigns/%d", campaignID), map[string]any{
		"status": "paused",
	}, s.jwtKey)
	if err != nil {
		t.Fatal(err)
	}
	req.SetPathValue("id", fmt.Sprintf("%d", campaignID))
	rec = httptest.NewRecorder()
	s.updateCampaign(rec, req)
	if rec.Code != 200 {
		t.Fatalf("update campaign status=%d body=%s", rec.Code, rec.Body.String())
	}

	// Add a member.
	req, err = authReq(http.MethodPost, fmt.Sprintf("/api/campaigns/%d/members", campaignID), map[string]any{
		"email": "member@hive.local",
		"role":  "member",
	}, s.jwtKey)
	if err != nil {
		t.Fatal(err)
	}
	req.SetPathValue("id", fmt.Sprintf("%d", campaignID))
	rec = httptest.NewRecorder()
	s.addCampaignMember(rec, req)
	if rec.Code != 201 {
		t.Fatalf("add member status=%d body=%s", rec.Code, rec.Body.String())
	}

	// List members.
	req, err = authReq(http.MethodGet, fmt.Sprintf("/api/campaigns/%d/members", campaignID), nil, s.jwtKey)
	if err != nil {
		t.Fatal(err)
	}
	req.SetPathValue("id", fmt.Sprintf("%d", campaignID))
	rec = httptest.NewRecorder()
	s.listCampaignMembers(rec, req)
	if rec.Code != 200 {
		t.Fatalf("list members status=%d body=%s", rec.Code, rec.Body.String())
	}

	// Get stats.
	req, err = authReq(http.MethodGet, fmt.Sprintf("/api/campaigns/%d/stats", campaignID), nil, s.jwtKey)
	if err != nil {
		t.Fatal(err)
	}
	req.SetPathValue("id", fmt.Sprintf("%d", campaignID))
	rec = httptest.NewRecorder()
	s.getCampaignStats(rec, req)
	if rec.Code != 200 {
		t.Fatalf("get stats status=%d body=%s", rec.Code, rec.Body.String())
	}

	// Delete the campaign.
	req, err = authReq(http.MethodDelete, fmt.Sprintf("/api/campaigns/%d", campaignID), nil, s.jwtKey)
	if err != nil {
		t.Fatal(err)
	}
	req.SetPathValue("id", fmt.Sprintf("%d", campaignID))
	rec = httptest.NewRecorder()
	s.deleteCampaign(rec, req)
	if rec.Code != 200 {
		t.Fatalf("delete campaign status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestCampaignTasks(t *testing.T) {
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

	// Create a team.
	req, err := authReq(http.MethodPost, "/api/teams", map[string]any{
		"name": "Red Team",
		"slug": "red-team",
	}, s.jwtKey)
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	s.createTeam(rec, req)
	var created struct {
		ID int64 `json:"id"`
	}
	json.Unmarshal(rec.Body.Bytes(), &created)
	teamID := created.ID

	// Create a campaign.
	req, err = authReq(http.MethodPost, "/api/campaigns", map[string]any{
		"team_id": teamID,
		"name":    "Q3 External Pentest",
	}, s.jwtKey)
	if err != nil {
		t.Fatal(err)
	}
	rec = httptest.NewRecorder()
	s.createCampaign(rec, req)
	json.Unmarshal(rec.Body.Bytes(), &created)
	campaignID := created.ID

	// Create a task directly in the DB.
	task, err := m.CreateTaskWithOptions("Test Task", "test goal", db.TaskCreateOptions{})
	if err != nil {
		t.Fatal(err)
	}

	// Add task to campaign.
	req, err = authReq(http.MethodPost, fmt.Sprintf("/api/campaigns/%d/tasks", campaignID), map[string]any{
		"task_id": task.ID,
	}, s.jwtKey)
	if err != nil {
		t.Fatal(err)
	}
	req.SetPathValue("id", fmt.Sprintf("%d", campaignID))
	rec = httptest.NewRecorder()
	s.addCampaignTask(rec, req)
	if rec.Code != 201 {
		t.Fatalf("add task status=%d body=%s", rec.Code, rec.Body.String())
	}

	// List campaign tasks.
	req, err = authReq(http.MethodGet, fmt.Sprintf("/api/campaigns/%d/tasks", campaignID), nil, s.jwtKey)
	if err != nil {
		t.Fatal(err)
	}
	req.SetPathValue("id", fmt.Sprintf("%d", campaignID))
	rec = httptest.NewRecorder()
	s.listCampaignTasks(rec, req)
	if rec.Code != 200 {
		t.Fatalf("list tasks status=%d body=%s", rec.Code, rec.Body.String())
	}
	var tasks []CampaignTask
	json.Unmarshal(rec.Body.Bytes(), &tasks)
	if len(tasks) == 0 {
		t.Fatal("no tasks returned")
	}
	if tasks[0].ID != task.ID {
		t.Fatalf("unexpected task id: %s want %s", tasks[0].ID, task.ID)
	}

	// Clean up the task.
	_, _ = m.DeleteTask(task.ID, DeleteTaskOptions{})
}

func TestTeamConflictAndValidation(t *testing.T) {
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

	// Missing name.
	req, err := authReq(http.MethodPost, "/api/teams", map[string]any{}, s.jwtKey)
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	s.createTeam(rec, req)
	if rec.Code != 400 {
		t.Fatalf("expected 400 for missing name, got %d", rec.Code)
	}

	// Invalid slug.
	req, err = authReq(http.MethodPost, "/api/teams", map[string]any{
		"name": "Bad Team",
		"slug": "BAD SLUG!",
	}, s.jwtKey)
	if err != nil {
		t.Fatal(err)
	}
	rec = httptest.NewRecorder()
	s.createTeam(rec, req)
	if rec.Code != 400 {
		t.Fatalf("expected 400 for invalid slug, got %d", rec.Code)
	}

	// Duplicate slug.
	req, err = authReq(http.MethodPost, "/api/teams", map[string]any{
		"name": "Team One",
		"slug": "team-one",
	}, s.jwtKey)
	if err != nil {
		t.Fatal(err)
	}
	rec = httptest.NewRecorder()
	s.createTeam(rec, req)
	if rec.Code != 201 {
		t.Fatalf("first create status=%d body=%s", rec.Code, rec.Body.String())
	}
	req, err = authReq(http.MethodPost, "/api/teams", map[string]any{
		"name": "Team Two",
		"slug": "team-one",
	}, s.jwtKey)
	if err != nil {
		t.Fatal(err)
	}
	rec = httptest.NewRecorder()
	s.createTeam(rec, req)
	if rec.Code != 409 {
		t.Fatalf("expected 409 for duplicate slug, got %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestInvalidCampaignCombinations(t *testing.T) {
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

	// Missing team_id.
	req, err := authReq(http.MethodPost, "/api/campaigns", map[string]any{
		"name": "No Team Campaign",
	}, s.jwtKey)
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	s.createCampaign(rec, req)
	if rec.Code != 400 {
		t.Fatalf("expected 400 for missing team_id, got %d", rec.Code)
	}

	// Non-existent campaign.
	req, err = authReq(http.MethodGet, "/api/campaigns/999999", nil, s.jwtKey)
	if err != nil {
		t.Fatal(err)
	}
	req.SetPathValue("id", "999999")
	rec = httptest.NewRecorder()
	s.getCampaign(rec, req)
	if rec.Code != 404 {
		t.Fatalf("expected 404 for missing campaign, got %d", rec.Code)
	}
}

func TestValidSlug(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"red-team", true},
		{"team1", true},
		{"a-b-c", true},
		{"", false},
		{"BAD SLUG", false},
		{"team_underscore", false},
		{"team.dot", false},
	}
	for _, c := range cases {
		if got := validSlug(c.in); got != c.want {
			t.Errorf("validSlug(%q)=%v want %v", c.in, got, c.want)
		}
	}
}

func TestValidRole(t *testing.T) {
	for _, role := range []string{"owner", "admin", "member", "viewer"} {
		if !validRole(role) {
			t.Errorf("validRole(%q) should be true", role)
		}
	}
	if validRole("invalid") {
		t.Error("validRole('invalid') should be false")
	}
}
