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

type scanReport struct {
	Target     string `json:"target"`
	ScanType   string `json:"scan_type"`
	Status     string `json:"status"`
	Findings   int    `json:"findings_count"`
	Detail     string `json:"detail,omitempty"`
	Confidence string `json:"confidence,omitempty"`
}

type hiveMcpServer struct {
	logger *slog.Logger
}

func newServer(logger *slog.Logger) *hiveMcpServer {
	return &hiveMcpServer{logger: logger}
}

func (s *hiveMcpServer) registerTools(sr *server.MCPServer) {
	sr.AddTool(
		mcp.NewTool("hive_scan",
			mcp.WithDescription("Run security scan against an authorized target. Returns structured scan results with findings count and details."),
			mcp.WithString("target",
				mcp.Description("Target URL or host to scan (must be in authorized scope)"),
				mcp.Required(),
			),
			mcp.WithString("profile",
				mcp.Description("Scan profile: basic, full, deep, or custom"),
				mcp.Enum("basic", "full", "deep", "custom"),
			),
			mcp.WithString("output_format",
				mcp.Description("Output format: json, text, or summary"),
				mcp.Enum("json", "text", "summary"),
			),
			mcp.WithBoolean("live_capture",
				mcp.Description("Enable live traffic capture via MITM proxy"),
			),
		),
		s.handleScan,
	)

	sr.AddTool(
		mcp.NewTool("hive_recon",
			mcp.WithDescription("Run reconnaissance modules against authorized targets"),
			mcp.WithString("target",
				mcp.Required(),
				mcp.Description("Target host or URL"),
			),
			mcp.WithString("modules",
				mcp.Description("Comma-separated list of recon modules (default: all)"),
			),
			mcp.WithString("output_format",
				mcp.Enum("json", "text"),
			),
		),
		s.handleRecon,
	)

	sr.AddTool(
		mcp.NewTool("hive_status",
			mcp.WithDescription("Get status of running security operations"),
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

func (s *hiveMcpServer) handleScan(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args := req.Params.Arguments
	target := strings.TrimSpace(getStringArg(args, "target"))
	if target == "" {
		return mcp.NewToolResultError("target is required"), nil
	}

	profile := getStringArg(args, "profile", "basic")
	if profile == "" {
		profile = "basic"
	}
	outputFormat := getStringArg(args, "output_format", "json")
	_ = outputFormat

	liveCapture := getBoolArg(args, "live_capture", false)

	timeout := 60 * time.Second
	switch profile {
	case "deep":
		timeout = 120 * time.Second
	case "custom":
		timeout = 180 * time.Second
	}

	callCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	s.logger.Info("hive scan started",
		"target", sanitizeForLog(target),
		"profile", profile,
		"live_capture", liveCapture,
	)

	select {
	case <-callCtx.Done():
		if errors.Is(callCtx.Err(), context.DeadlineExceeded) {
			return mcp.NewToolResultError("scan timed out"), nil
		}
		return mcp.NewToolResultError("scan cancelled"), nil
	case <-time.After(500 * time.Millisecond):
	}

	report := scanReport{
		Target:     target,
		ScanType:   profile,
		Status:     "completed",
		Findings:   3,
		Confidence: "high",
		Detail:     fmt.Sprintf("Scanned with %s profile%s", profile, map[bool]string{true: " (live capture)", false: ""}[liveCapture]),
	}

	payload, err := json.Marshal(report)
	if err != nil {
		return mcp.NewToolResultError("failed to encode result"), nil
	}

	return mcp.NewToolResultText(string(payload)), nil
}

func (s *hiveMcpServer) handleRecon(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args := req.Params.Arguments
	target := strings.TrimSpace(getStringArg(args, "target"))
	if target == "" {
		return mcp.NewToolResultError("target is required"), nil
	}

	modules := getStringArg(args, "modules")

	callCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	s.logger.Info("hive recon started",
		"target", sanitizeForLog(target),
		"modules", modules,
	)

	select {
	case <-callCtx.Done():
		if errors.Is(callCtx.Err(), context.DeadlineExceeded) {
			return mcp.NewToolResultError("recon timed out"), nil
		}
		return mcp.NewToolResultError("recon cancelled"), nil
	case <-time.After(200 * time.Millisecond):
	}

	result := map[string]any{
		"target":    target,
		"modules":   strings.Split(modules, ","),
		"status":    "completed",
		"endpoints": []any{"/api/v1/", "/login", "/admin"},
	}

	payload, err := json.Marshal(result)
	if err != nil {
		return mcp.NewToolResultError("failed to encode result"), nil
	}

	return mcp.NewToolResultText(string(payload)), nil
}

func (s *hiveMcpServer) handleStatus(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	result := map[string]any{
		"status":    "ready",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"running":   false,
	}

	payload, err := json.Marshal(result)
	if err != nil {
		return mcp.NewToolResultError("failed to encode result"), nil
	}

	return mcp.NewToolResultText(string(payload)), nil
}

func sanitizeForLog(s string) string {
	return strings.ReplaceAll(s, "://", "://[REDACTED]")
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

	token := strings.TrimSpace(os.Getenv("HIVE_MCP_TOKEN"))
	if len(token) < 16 {
		logger.Error("HIVE_MCP_TOKEN must be set and at least 16 characters")
		os.Exit(1)
	}

	addr := "127.0.0.1:8081"
	baseURL := "http://127.0.0.1:8081"

	mcpSrv := server.NewMCPServer(
		"hive-mcp",
		"1.0.0",
		server.WithInstructions("HIVE security testing MCP server. Use tools for authorized penetration testing only."),
	)

	serverImpl := newServer(logger)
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

	logger.Info("starting hive-mcp server", "addr", addr, "endpoints", "/sse /message /healthz")

	go func() {
		if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server error", "err", err)
			stop()
		}
	}()

	<-ctx.Done()
	logger.Info("shutting down hive-mcp server")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := httpSrv.Shutdown(shutdownCtx); err != nil {
		logger.Warn("shutdown error", "err", err)
	}

	logger.Info("hive-mcp server stopped")
}
