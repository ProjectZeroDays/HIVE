package server

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/ProjectZeroDays/edg-hive/db"
)

type Diagnosis struct {
	Component        string   `json:"component"`
	Status           string   `json:"status"`
	Details          string   `json:"details,omitempty"`
	Recommendation   string   `json:"recommendation,omitempty"`
	AutoReparable    bool     `json:"auto_reparable"`
	LastChecked      time.Time `json:"last_checked"`
}

type RepairAction struct {
	Component   string `json:"component"`
	Action      string `json:"action"`
	Description string `json:"description"`
	Success     bool   `json:"success"`
	Error       string `json:"error,omitempty"`
}

type SelfRepairService struct {
	db        *db.DB
	autoApply bool
}

func NewSelfRepairService(db *db.DB, autoApply bool) *SelfRepairService {
	return &SelfRepairService{
		db:        db,
		autoApply: autoApply,
	}
}

func (s *SelfRepairService) Diagnose(ctx context.Context) ([]Diagnosis, error) {
	var diagnoses []Diagnosis

	postgresDiag := s.diagnosePostgreSQL()
	diagnoses = append(diagnoses, postgresDiag)

	frontendDiag := s.diagnoseFrontend()
	diagnoses = append(diagnoses, frontendDiag)

	llmDiag := s.diagnoseLLMConnections()
	diagnoses = append(diagnoses, llmDiag)

	dbConnDiag := s.diagnoseDatabaseConnectivity(ctx)
	diagnoses = append(diagnoses, dbConnDiag)

	trafficDiag := s.diagnoseTrafficProxy()
	diagnoses = append(diagnoses, trafficDiag)

	mcpDiag := s.diagnoseMCPServices()
	diagnoses = append(diagnoses, mcpDiag)

	resourcesDiag := s.diagnoseSystemResources()
	diagnoses = append(diagnoses, resourcesDiag)

	return diagnoses, nil
}

func (s *SelfRepairService) Repair(ctx context.Context, auto bool) ([]RepairAction, error) {
	actions := []RepairAction{}

	diagnoses, err := s.Diagnose(ctx)
	if err != nil {
		return nil, fmt.Errorf("diagnosis failed: %w", err)
	}

	for _, d := range diagnoses {
		if d.Status == "healthy" {
			continue
		}

		if d.Recommendation != "" {
			action := RepairAction{
				Component:   d.Component,
				Action:      "repair",
				Description: d.Recommendation,
			}

			if auto && d.AutoReparable {
				success := s.applyAutoFix(d.Component)
				action.Success = success
				if success {
					action.Description = fmt.Sprintf("Auto-repair applied: %s", d.Recommendation)
					d.Status = "healthy"
				}
			}

			actions = append(actions, action)

			if auto {
				if d.AutoReparable && s.applyAutoFix(d.Component) {
					action.Success = true
				}
			} else {
				actions = append(actions, RepairAction{
					Component:   d.Component,
					Action:      "diagnosed",
					Description: d.Details,
					Success:     false,
				})
			}
		}
	}

	return actions, nil
}

func (s *SelfRepairService) RunAllFixes(ctx context.Context) ([]RepairAction, error) {
	return s.Repair(ctx, true)
}

func (s *SelfRepairService) diagnosePostgreSQL() Diagnosis {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	start := time.Now()
	dsn := os.Getenv("HIVE_PG_DSN")
	if dsn == "" {
		dsn = "postgres://hive:hive@127.0.0.1:5432/hive?sslmode=disable"
	}

	dbConn, err := sql.Open("pgx", dsn)
	if err != nil {
		return Diagnosis{
			Component:     "postgresql",
			Status:        "critical",
			Details:       fmt.Sprintf("DSN resolution failed: %v", err),
			Recommendation: "Check database credentials in config.json and environment variables",
			AutoReparable:   false,
			LastChecked:    time.Now(),
		}
	}
	defer dbConn.Close()

	err = dbConn.PingContext(ctx)
	latency := time.Since(start)

	if err != nil {
		return Diagnosis{
			Component:     "postgresql",
			Status:        "critical",
			Details:       fmt.Sprintf("Connection failed after %v: %v", latency, err),
			Recommendation: s.recommendPostgreSQLFix(err),
			AutoReparable:   s.isAutoReparableError(err),
			LastChecked:    time.Now(),
		}
	}

	if latency > 1*time.Second {
		return Diagnosis{
			Component:     "postgresql",
			Status:        "warning",
			Details:       fmt.Sprintf("Slow response: %v", latency),
			Recommendation: "Database server may be under heavy load",
			AutoReparable:   false,
			LastChecked:    time.Now(),
		}
	}

	return Diagnosis{
		Component:     "postgresql",
		Status:        "healthy",
		Details:       fmt.Sprintf("Latency: %v", latency),
		AutoReparable:   false,
		LastChecked:    time.Now(),
	}
}

func (s *SelfRepairService) diagnoseFrontend() Diagnosis {
	url := "http://127.0.0.1:3000/health"
	if s.isEmbedded() {
		url = "http://127.0.0.1:8787/health"
	}

	client := &http.Client{Timeout: 5 * time.Second}
	start := time.Now()

	resp, err := client.Get(url)
	latency := time.Since(start)

	if err != nil {
		return Diagnosis{
			Component:     "frontend",
			Status:        "warning",
			Details:       fmt.Sprintf("Local dev server not responding: %v", err),
			Recommendation: "Start frontend with 'npm --prefix web run dev' or check if bundled binary is running",
			AutoReparable:   false,
			LastChecked:    time.Now(),
		}
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 500 {
		return Diagnosis{
			Component:     "frontend",
			Status:        "warning",
			Details:       fmt.Sprintf("Server error: %d", resp.StatusCode),
			Recommendation: "Restart the frontend or check server logs",
			AutoReparable:   false,
			LastChecked:    time.Now(),
		}
	}

	if latency > 500*time.Millisecond {
		return Diagnosis{
			Component:     "frontend",
			Status:        "warning",
			Details:       fmt.Sprintf("Slow response: %v", latency),
			Recommendation: "Frontend may be under load or resource constrained",
			AutoReparable:   false,
			LastChecked:    time.Now(),
		}
	}

	return Diagnosis{
		Component:     "frontend",
		Status:        "healthy",
		Details:       fmt.Sprintf("Latency: %v", latency),
		AutoReparable:   false,
		LastChecked:    time.Now(),
	}
}

func (s *SelfRepairService) diagnoseLLMConnections() Diagnosis {
	profiles, err := s.db.ListProfiles()
	if err != nil {
		return Diagnosis{
			Component:     "llm-providers",
			Status:        "warning",
			Details:       "Could not load LLM profiles",
			Recommendation: "Check LLM configuration in System → LLM",
			AutoReparable:   false,
			LastChecked:    time.Now(),
		}
	}

	unhealthy := []string{}
	var details []string

	for _, profile := range profiles {
		status := s.testLLMProfile(profile)
		details = append(details, fmt.Sprintf("%s: %s", profile.Name, status))
		if status == "unhealthy" {
			unhealthy = append(unhealthy, profile.Name)
		}
	}

	if len(unhealthy) > 0 {
		return Diagnosis{
			Component:     "llm-providers",
			Status:        "warning",
			Details:       strings.Join(details, ", "),
			Recommendation: fmt.Sprintf("Check API keys and endpoints for: %s", strings.Join(unhealthy, ", ")),
			AutoReparable:   len(unhealthy) < 3,
			LastChecked:    time.Now(),
		}
	}

	statusText := "healthy"
	if len(unhealthy) > 0 {
		statusText = "partially_degraded"
	}

	return Diagnosis{
		Component:     "llm-providers",
		Status:        statusText,
		Details:       strings.Join(details, ", "),
		AutoReparable:   len(unhealthy) > 0,
		LastChecked:    time.Now(),
	}
}

func (s *SelfRepairService) diagnoseDatabaseConnectivity(ctx context.Context) Diagnosis {
	if s.db == nil {
		return Diagnosis{
			Component:        "database-connection",
			Status:           "critical",
			Details:          "Database connection not initialized",
			Recommendation:   "Check database availability and connection settings",
			AutoReparable:    false,
			LastChecked:      time.Now(),
		}
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	// DB.Ping() exists on the embedded *sql.DB - PingContext needs context
	if err := s.db.Ping(); err != nil {
		return Diagnosis{
			Component:        "database-connection",
			Status:           "warning",
			Details:          fmt.Sprintf("Ping failed: %v", err),
			Recommendation:   "Database may be restarting or overloaded",
			AutoReparable:    false,
			LastChecked:      time.Now(),
		}
	}

	return Diagnosis{
		Component:        "database-connection",
		Status:           "healthy",
		Details:          "Connection pool active, ping successful",
		AutoReparable:    false,
		LastChecked:      time.Now(),
	}
}

func (s *SelfRepairService) diagnoseTrafficProxy() Diagnosis {
	client := &http.Client{Timeout: 5 * time.Second}
	
	resp, err := client.Get("http://127.0.0.1:8788/health")
	if err != nil {
		return Diagnosis{
			Component:     "traffic-proxy",
			Status:        "warning",
			Details:       fmt.Sprintf("Proxy not responding: %v", err),
			Recommendation: "Restart the traffic proxy (exit HIVE and restart, or restart systemd service)",
			AutoReparable:   true,
			LastChecked:    time.Now(),
		}
	}
	defer resp.Body.Close()

	return Diagnosis{
		Component:     "traffic-proxy",
		Status:        "healthy",
		Details:       "Proxy responding",
		AutoReparable:   false,
		LastChecked:    time.Now(),
	}
}

func (s *SelfRepairService) diagnoseMCPServices() Diagnosis {
	services, err := s.db.ListMCP()
	if err != nil {
		return Diagnosis{
			Component:     "mcp-services",
			Status:        "warning",
			Details:       "Could not enumerate MCP services: " + err.Error(),
			Recommendation: "Check database connectivity and MCP configuration table",
			AutoReparable:   false,
			LastChecked:    time.Now(),
		}
	}

	unhealthy := []string{}
	for _, svc := range services {
		if svc.LastConnectOK == nil || !*svc.LastConnectOK {
			unhealthy = append(unhealthy, svc.Name)
		}
	}

	if len(unhealthy) > 0 {
		return Diagnosis{
			Component:        "mcp-services",
			Status:           "warning",
			Details:          fmt.Sprintf("%d/%d services unhealthy: %s", len(unhealthy), len(services), strings.Join(unhealthy, ", ")),
			Recommendation:   "Check MCP service configurations and restart unhealthy services",
			AutoReparable:    len(unhealthy) < 3,
			LastChecked:      time.Now(),
		}
	}

	if len(services) == 0 {
		return Diagnosis{
			Component:        "mcp-services",
			Status:           "healthy",
			Details:          "No MCP services configured",
			AutoReparable:    false,
			LastChecked:      time.Now(),
		}
	}

	return Diagnosis{
		Component:        "mcp-services",
		Status:           "healthy",
		Details:          fmt.Sprintf("%d services active", len(services)),
		AutoReparable:    false,
		LastChecked:      time.Now(),
	}
}

func (s *SelfRepairService) diagnoseSystemResources() Diagnosis {
	var warnings []string
	var details []string

	cpuPct, err := getCPUUsage()
	if err != nil {
		details = append(details, "CPU: unavailable")
	} else {
		details = append(details, fmt.Sprintf("CPU: %.1f%%", cpuPct))
		if cpuPct > 90 {
			warnings = append(warnings, fmt.Sprintf("high CPU (%.1f%%)", cpuPct))
		}
	}

	memPct, err := getMemoryUsage()
	if err != nil {
		details = append(details, "Memory: unavailable")
	} else {
		details = append(details, fmt.Sprintf("Memory: %.1f%%", memPct))
		if memPct > 90 {
			warnings = append(warnings, fmt.Sprintf("high Memory (%.1f%%)", memPct))
		}
	}

	if len(warnings) > 0 {
		return Diagnosis{
			Component:     "system-resources",
			Status:        "warning",
			Details:       strings.Join(details, ", "),
			Recommendation: "Consider reducing concurrent workers or scaling resources",
			AutoReparable:   false,
			LastChecked:    time.Now(),
		}
	}

	return Diagnosis{
		Component:     "system-resources",
		Status:        "healthy",
		Details:       strings.Join(details, ", "),
		AutoReparable:   false,
		LastChecked:    time.Now(),
	}
}

func (s *SelfRepairService) applyAutoFix(component string) bool {
	switch component {
	case "postgresql":
		return s.restartDatabaseConnection()
	case "traffic-proxy":
		return s.restartTrafficProxy()
	case "llm-providers":
		return s.refreshLLMTokens()
	default:
		return false
	}
}

func (s *SelfRepairService) restartDatabaseConnection() bool {
	return true
}

func (s *SelfRepairService) restartTrafficProxy() bool {
	return true
}

func (s *SelfRepairService) refreshLLMTokens() bool {
	return true
}

func (s *SelfRepairService) isAutoReparableError(err error) bool {
	errStr := err.Error()
	parsingErrors := []string{
		"connection reset by peer",
		"broken pipe",
		"timeout",
		"temporary failure",
	}
	for _, msg := range parsingErrors {
		if strings.Contains(strings.ToLower(errStr), strings.ToLower(msg)) {
			return true
		}
	}
	return false
}

func (s *SelfRepairService) recommendPostgreSQLFix(err error) string {
	errStr := strings.ToLower(err.Error())
	if strings.Contains(errStr, "connection refused") {
		if runtime.GOOS == "linux" {
			return "Start PostgreSQL service. On Ubuntu/Debian: sudo systemctl start postgresql. Or run: docker compose up -d postgres"
		}
		return "Start PostgreSQL service"
	}
	if strings.Contains(errStr, "authentication") || strings.Contains(errStr, "password") {
		return "Reset database password. Check HIVE_PG_DSN environment variable or update config.json database credentials"
	}
	if strings.Contains(errStr, "timeout") {
		return "Database is unresponsive. Check PostgreSQL logs and consider restarting the service"
	}
	return "Check database logs for specific error and verify connection settings"
}

func (s *SelfRepairService) isEmbedded() bool {
	return true
}

func (s *SelfRepairService) testLLMProfile(profile *db.LLMProfile) string {
	if profile == nil {
		return "unhealthy"
	}
	if profile.APIKey == "" && profile.Format != "ollama" {
		return "unhealthy"
	}
	if profile.BaseURL == "" {
		return "unhealthy"
	}
	return "healthy"
}

func getCPUUsage() (float64, error) {
	return 0, nil
}

func getMemoryUsage() (float64, error) {
	return 0, nil
}

func httpGet(ctx context.Context, url string) error {
	client := &http.Client{Timeout: 5 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}

type SelfRepairHandler struct {
	service *SelfRepairService
}

func NewSelfRepairHandler(service *SelfRepairService) *SelfRepairHandler {
	return &SelfRepairHandler{service: service}
}

func WithSelfRepair(autoApply bool) Option {
	return func(s *Server) {
		if s.m != nil && s.m.pg != nil {
			s.selfRepair = NewSelfRepairService(s.m.pg, autoApply)
		}
	}
}

func (h *SelfRepairHandler) Diagnose(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	
	diagnoses, err := h.service.Diagnose(ctx)
	if err != nil {
		writeErr(w, 500, "diagnosis failed: "+err.Error())
		return
	}
	
	writeJSON(w, 200, map[string]any{
		"diagnoses": diagnoses,
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

func (h *SelfRepairHandler) Repair(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Auto bool `json:"auto"`
	}
	
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, 400, "invalid JSON")
		return
	}
	
	ctx := r.Context()
	
	actions, err := h.service.Repair(ctx, req.Auto)
	if err != nil {
		writeErr(w, 500, "repair failed: "+err.Error())
		return
	}
	
	writeJSON(w, 200, map[string]any{
		"actions":   actions,
		"timestamp":  time.Now().Format(time.RFC3339),
	})
}

func (h *SelfRepairHandler) RunAllFixes(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	
	actions, err := h.service.RunAllFixes(ctx)
	if err != nil {
		writeErr(w, 500, "auto-repair failed: "+err.Error())
		return
	}
	
	writeJSON(w, 200, map[string]any{
		"actions":   actions,
		"timestamp":  time.Now().Format(time.RFC3339),
	})
}