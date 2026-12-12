package main

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

type authContextKey struct{}

type sliverSession struct {
	ID            int    `json:"id"`
	NodeName      string `json:"node_name"`
	IP            string `json:"ip"`
	Username      string `json:"username"`
	Platform      string `json:"platform"`
	Profile       string `json:"profile"`
	CreatedAt     string `json:"created_at"`
	Ping          string `json:"ping"`
	LastSeen      string `json:"last_seen"`
	Active        bool   `json:"active"`
	IsHeadless    bool   `json:"is_headless"`
	HasBeacon     bool   `json:"has_beacon"`
	ImpairLevel   int    `json:"imp_level"`
	IsImpared     bool   `json:"is_impared"`
	ParentProfile string `json:"parent_profile"`
	Group         string `json:"group"`
}

type sliverMcpServer struct {
	logger      *slog.Logger
	sliverURL   string
	sliverToken string
}

func newServer(logger *slog.Logger, url, token string) *sliverMcpServer {
	return &sliverMcpServer{
		logger:      logger,
		sliverURL:   strings.TrimSuffix(url, "/"),
		sliverToken: token,
	}
}

func (s *sliverMcpServer) registerTools(sr *server.MCPServer) {
	sr.AddTool(
		mcp.NewTool("sliver_sessions",
			mcp.WithDescription("List all active Sliver sessions"),
			mcp.WithString("filter",
				mcp.Description("Optional filter (active, headless, impared)"),
			),
			mcp.WithBoolean("show_details",
				mcp.Description("Include detailed session information"),
			),
		),
		s.handleSessions,
	)

	sr.AddTool(
		mcp.NewTool("sliver_session_detail",
			mcp.WithDescription("Get detailed information about a specific session"),
			mcp.WithString("session_id",
				mcp.Description("Session ID to query"),
				mcp.Required(),
			),
		),
		s.handleSessionDetail,
	)

	sr.AddTool(
		mcp.NewTool("sliver_list_listeners",
			mcp.WithDescription("List all configured Sliver listeners"),
		),
		s.handleListListeners,
	)

	sr.AddTool(
		mcp.NewTool("sliver_create_listener",
			mcp.WithDescription("Create a new Sliver listener"),
			mcp.WithString("protocol",
				mcp.Description("Listener protocol (http, ssl, tcp, udp, tls)"),
				mcp.Enum("http", "ssl", "tcp", "udp", "tls"),
				mcp.Required(),
			),
			mcp.WithString("protocol_config",
				mcp.Description("Protocol-specific configuration as JSON (e.g., {\"listen\":\":8080\"} for http)"),
				mcp.Required(),
			),
			mcp.WithString("name",
				mcp.Description("Listener name"),
			),
			mcp.WithString("group",
				mcp.Description("Group for the listener"),
			),
		),
		s.handleCreateListener,
	)

	sr.AddTool(
		mcp.NewTool("sliver_status",
			mcp.WithDescription("Get Sliver server status"),
		),
		s.handleStatus,
	)
}

func getStringArg(args map[string]interface{}, key string, defaults ...string) string {
	if v, ok := args[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	if len(defaults) > 0 {
		return defaults[0]
	}
	return ""
}

func getBoolArg(args map[string]interface{}, key string, defaults ...bool) bool {
	if v, ok := args[key]; ok {
		if b, ok := v.(bool); ok {
			return b
		}
	}
	if len(defaults) > 0 {
		return defaults[0]
	}
	return false
}

func getIntArg(args map[string]interface{}, key string, defaults ...int) int {
	if v, ok := args[key]; ok {
		if f, ok := v.(float64); ok {
			return int(f)
		}
	}
	if len(defaults) > 0 {
		return defaults[0]
	}
	return 0
}

func (s *sliverMcpServer) callSliverAPI(endpoint string, result any) error {
	callCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(callCtx, http.MethodGet, s.sliverURL+endpoint, nil)
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Bearer "+s.sliverToken)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 25 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("sliver API error %d", resp.StatusCode)
	}

	return json.NewDecoder(resp.Body).Decode(result)
}

func (s *sliverMcpServer) handleSessions(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args := req.Params.Arguments
	filter := getStringArg(args, "filter")
	showDetails := getBoolArg(args, "show_details", false)

	s.logger.Info("sliver sessions query", "filter", filter)

	var sessions []sliverSession
	result := struct {
		Records []sliverSession `json:"records"`
		Total   int             `json:"total"`
	}{
		Records: sessions,
	}

	if err := s.callSliverAPI("/api/sessions", &result); err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("failed to query sessions: %v", err)), nil
	}

	sessions = result.Records

	if showDetails {
		for i := range sessions {
			s.logger.Debug("session detail", "id", sessions[i].ID, "ip", sessions[i].IP)
		}
	}

	payload, err := json.Marshal(struct {
		Total    int             `json:"total"`
		Filtered bool            `json:"filtered,omitempty"`
		Sessions []sliverSession `json:"sessions"`
	}{
		Total:    result.Total,
		Sessions: sessions,
	})
	if err != nil {
		return mcp.NewToolResultError("failed to encode result"), nil
	}

	return mcp.NewToolResultText(string(payload)), nil
}

func (s *sliverMcpServer) handleSessionDetail(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args := req.Params.Arguments
	sessionID := getStringArg(args, "session_id")
	if sessionID == "" {
		return mcp.NewToolResultError("session_id is required"), nil
	}

	s.logger.Info("sliver session detail query", "session_id", sessionID)

	var session sliverSession
	endpoint := fmt.Sprintf("/api/sessions/%s", sessionID)

	if err := s.callSliverAPI(endpoint, &session); err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("failed to query session: %v", err)), nil
	}

	payload, err := json.Marshal(session)
	if err != nil {
		return mcp.NewToolResultError("failed to encode result"), nil
	}

	return mcp.NewToolResultText(string(payload)), nil
}

func (s *sliverMcpServer) handleListListeners(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	s.logger.Info("sliver listeners query")

	var result struct {
		Records []map[string]any `json:"records"`
		Total   int              `json:"total"`
	}

	if err := s.callSliverAPI("/api/listeners", &result); err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("failed to query listeners: %v", err)), nil
	}

	payload, err := json.Marshal(result)
	if err != nil {
		return mcp.NewToolResultError("failed to encode result"), nil
	}

	return mcp.NewToolResultText(string(payload)), nil
}

func (s *sliverMcpServer) handleCreateListener(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args := req.Params.Arguments
	protocol := getStringArg(args, "protocol")
	configStr := getStringArg(args, "protocol_config")
	name := getStringArg(args, "name")
	group := getStringArg(args, "group")

	if protocol == "" || configStr == "" {
		return mcp.NewToolResultError("protocol and protocol_config are required"), nil
	}

	s.logger.Info("sliver create listener", "protocol", protocol, "name", name)

	listenerReq := map[string]any{
		"protocol":        protocol,
		"protocol_config": configStr,
	}
	if name != "" {
		listenerReq["name"] = name
	}
	if group != "" {
		listenerReq["group"] = group
	}

	payload, err := json.Marshal(listenerReq)
	if err != nil {
		return mcp.NewToolResultError("failed to encode listener request"), nil
	}

	result := map[string]any{}
	callCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	httpReq, err := http.NewRequestWithContext(callCtx, http.MethodPost, s.sliverURL+"/api/listeners", strings.NewReader(string(payload)))
	if err != nil {
		return mcp.NewToolResultError("failed to create request"), nil
	}
	httpReq.Header.Set("Authorization", "Bearer "+s.sliverToken)
	httpReq.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 25 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("failed to create listener: %v", err)), nil
	}
	defer resp.Body.Close()

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return mcp.NewToolResultError("failed to decode response"), nil
	}

	respPayload, err := json.Marshal(result)
	if err != nil {
		return mcp.NewToolResultError("failed to encode result"), nil
	}

	return mcp.NewToolResultText(string(respPayload)), nil
}

func (s *sliverMcpServer) handleStatus(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var result struct {
		Server struct {
			URL      string `json:"url"`
			Version  string `json:"version"`
			Auth     string `json:"auth"`
			MaxConns int    `json:"maxconn"`
		} `json:"server"`
		Storage struct {
			Driver string `json:"driver"`
		} `json:"storage"`
	}

	if err := s.callSliverAPI("/api/version", &result); err != nil {
		status := map[string]any{"status": "error", "error": err.Error()}
		payload, _ := json.Marshal(status)
		return mcp.NewToolResultText(string(payload)), nil
	}

	status := map[string]any{
		"status":    "connected",
		"url":       s.sliverURL,
		"version":   result.Server.Version,
		"storage":   result.Storage.Driver,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	}

	payload, err := json.Marshal(status)
	if err != nil {
		return mcp.NewToolResultError("failed to encode result"), nil
	}

	return mcp.NewToolResultText(string(payload)), nil
}

const authHeaderKey = "Authorization"
const bearerPrefix = "Bearer "

func authMiddleware(next http.Handler, expectedToken string, logger *slog.Logger) http.Handler {
	expected := []byte(expectedToken)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get(authHeaderKey)
		if !strings.HasPrefix(header, bearerPrefix) {
			logger.Warn("missing bearer token", "path", r.URL.Path)
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		provided := []byte(strings.TrimPrefix(header, bearerPrefix))
		if subtle.ConstantTimeCompare(provided, expected) != 1 {
			logger.Warn("invalid token", "path", r.URL.Path)
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		ctx := r.Context()
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	token := strings.TrimSpace(os.Getenv("SLIVER_MCP_TOKEN"))
	if len(token) < 16 {
		logger.Error("SLIVER_MCP_TOKEN must be set and at least 16 characters")
		os.Exit(1)
	}

	sliverURL := strings.TrimSpace(os.Getenv("SLIVER_MCP_URL"))
	if sliverURL == "" {
		sliverURL = "http://127.0.0.1:8082"
	}
	if len(sliverURL) < 8 {
		logger.Error("SLIVER_MCP_URL must be a valid URL")
		os.Exit(1)
	}

	addr := "127.0.0.1:8082"
	baseURL := "http://127.0.0.1:8082"

	mcpSrv := server.NewMCPServer(
		"sliver-mcp",
		"1.0.0",
		server.WithInstructions("HIVE Sliver C2 MCP server. Provides tools for managing Sliver sessions and listeners."),
	)

	serverImpl := newServer(logger, sliverURL, token)
	serverImpl.registerTools(mcpSrv)

	sseSrv := server.NewSSEServer(
		mcpSrv,
		server.WithBaseURL(baseURL),
		server.WithSSEEndpoint("/sse"),
		server.WithMessageEndpoint("/message"),
	)

	mux := http.NewServeMux()
	mux.Handle("/sse", authMiddleware(sseSrv, token, logger))
	mux.Handle("/message", authMiddleware(sseSrv, token, logger))
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	httpSrv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	logger.Info("starting sliver-mcp server", "addr", addr, "sliver_url", sliverURL, "endpoints", "/sse /message /healthz")

	go func() {
		if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server error", "err", err)
			stop()
		}
	}()

	<-ctx.Done()
	logger.Info("shutting down sliver-mcp server")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := httpSrv.Shutdown(shutdownCtx); err != nil {
		logger.Warn("shutdown error", "err", err)
	}

	logger.Info("sliver-mcp server stopped")
}
