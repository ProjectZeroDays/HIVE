package main

// hive-providers: provider registry, key storage, live connectivity test.
// Keys persist to <data>/providers.json at 0600. Free-only entries are forced
// onto their free route so a saved key cannot silently bill.
// Keys may also arrive from the environment at startup (see seedFromEnv).

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type provider struct {
	ID       string   `json:"id"`
	Label    string   `json:"label"`
	BaseURL  string   `json:"base_url"`
	Kind     string   `json:"kind"`
	FreeOnly bool     `json:"free_only"`
	Models   []string `json:"models"`
	Note     string   `json:"note,omitempty"`
	HasKey   bool     `json:"has_key"`
	KeyHint  string   `json:"key_hint,omitempty"`
	Model    string   `json:"model,omitempty"`
}

var providerCatalog = []provider{
	{"numes", "Numes", "https://api.numes.ai/api/v1", "openai", true,
		[]string{"deepseek/deepseek-v4.1-flash", "z-ai/glm-5.3", "z-ai/glm-5.3-flash"},
		"marketplace gateway, free route only", false, "", ""},
	{"abliteration", "Abliteration", "https://api.abliteration.ai/v1", "openai", false,
		[]string{"abliterated-model"}, "uncensored", false, "", ""},
	{"venice", "Venice", "https://api.venice.ai/api/v1", "openai", false,
		[]string{"venice-uncensored", "qwen3-235b"}, "private inference", false, "", ""},
	{"openrouter-free", "OpenRouter (free)", "https://openrouter.ai/api/v1", "openai", true,
		[]string{"openrouter/free"}, "free models only", false, "", ""},
	{"zai", "Z.ai (pay as you go)", "https://api.z.ai/api/paas/v4", "openai", false,
		[]string{"glm-5.4", "glm-5.1"}, "", false, "", ""},
	{"zai-coding", "Z.ai (Coding Plan)", "https://api.z.ai/api/coding/paas/v4", "openai", false,
		[]string{"glm-5.4", "glm-5.1"}, "plan keys only", false, "", ""},
	{"xiaomi", "Xiaomi MiMo", "https://api.xiaomimimo.com/v1", "openai", false,
		[]string{"mimo-v2.6-pro", "mimo-v2.5-pro"}, "", false, "", ""},
	{"kimi-coding", "Kimi (subscription)", "https://api.kimi.com/coding/v1", "openai", false,
		[]string{"k3", "k3-256k"}, "Kimi Code keys only", false, "", ""},
	{"kimi", "Kimi (developer)", "https://api.moonshot.ai/v1", "openai", false,
		[]string{"kimi-k2.7-code", "kimi-k2.6"}, "pay per token", false, "", ""},
	{"openai", "OpenAI", "https://api.openai.com/v1", "openai", false,
		[]string{"gpt-6", "gpt-6-mini"}, "", false, "", ""},
	{"anthropic", "Anthropic", "https://api.anthropic.com/v1", "anthropic", false,
		[]string{"claude-opus-4-6", "claude-sonnet-4-6"}, "Messages shape", false, "", ""},
	{"google", "Google", "https://generativelanguage.googleapis.com/v1beta/openai", "openai", false,
		[]string{"gemini-3-pro", "gemini-3-flash"}, "", false, "", ""},
	{"hf", "Hugging Face", "https://router.huggingface.co/v1", "openai", false,
		[]string{"Qwen/Qwen3-Coder-30B-A3B-Instruct"}, "router", false, "", ""},
	{"copilot", "GitHub Copilot", "https://api.githubcopilot.com", "copilot", false,
		[]string{"gpt-5.4", "claude-sonnet-4-6"}, "ghu_ token, exchanged", false, "", ""},
	{"alibaba", "Alibaba DashScope", "https://dashscope-intl.aliyuncs.com/compatible-mode/v1", "openai", false,
		[]string{"qwen3-max", "qwen3-coder-plus"}, "international", false, "", ""},
}

type providerState struct {
	Key   string `json:"key"`
	Model string `json:"model"`
}

type providerStore struct {
	mu    sync.Mutex
	Items map[string]providerState
}

var providers = &providerStore{Items: map[string]providerState{}}

var copilotMu sync.Mutex
var copilotToken string
var copilotExpiry time.Time

func envID(id string) string { return strings.ToUpper(strings.ReplaceAll(id, "-", "_")) }

func (s *providerStore) path() string { return filepath.Join(s.m.dir, "providers.json") }

func (s *providerStore) load() {
	b, err := os.ReadFile(s.path())
	if err != nil {
		return
	}
	_ = json.Unmarshal(b, &s.Items)
}

func (s *providerStore) save() error {
	b, err := json.MarshalIndent(s.Items, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path()), 0o700); err != nil {
		return err
	}
	if err := os.WriteFile(s.path(), b, 0o600); err != nil {
		return err
	}
	return os.Chmod(s.path(), 0o600)
}

// seedFromEnv bootstraps the store from .env so the app starts configured.
// A key already saved in providers.json wins over the environment.
func seedFromEnv() {
	for i := range providerCatalog {
		p := &providerCatalog[i]
		if v := os.Getenv("HIVE_KEY_" + envID(p.ID)); v != "" {
			if st, ok := providers.Items[p.ID]; !ok || st.Key == "" {
				st.Key = v
				providers.Items[p.ID] = st
			}
		}
	}
	d := os.Getenv("HIVE_LLM_PROVIDER")
	if d == "" {
		return
	}
	p := findProvider(d)
	if p == nil {
		return
	}
	st := providers.Items[p.ID]
	if st.Key == "" {
		st.Key = os.Getenv("HIVE_LLM_API_KEY")
	}
	if st.Model == "" {
		st.Model = os.Getenv("HIVE_LLM_MODEL")
	}
	providers.Items[p.ID] = st
}

func findProvider(id string) *provider {
	for i := range providerCatalog {
		if providerCatalog[i].ID == id {
			return &providerCatalog[i]
		}
	}
	return nil
}

// freeModel keeps a free-only provider on its free route.
func freeModel(p *provider, model string) string {
	if !p.FreeOnly {
		return model
	}
	if p.ID == "openrouter-free" {
		if model == "" || model == "openrouter/free" {
			return "openrouter/free"
		}
		if !strings.HasSuffix(model, ":free") {
			return model + ":free"
		}
		return model
	}
	if strings.HasSuffix(model, ":free") {
		return model
	}
	return model + ":free"
}

type errStatus int

func (e errStatus) Error() string { return "upstream returned " + http.StatusText(int(e)) }

func (s *server) copilotBearer(key string) (string, error) {
	copilotMu.Lock()
	defer copilotMu.Unlock()
	if copilotToken != "" && time.Now().Before(copilotExpiry) {
		return copilotToken, nil
	}
	req, err := http.NewRequest("GET", "https://api.github.com/copilot_internal/v2/token", nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("User-Agent", "HIVE")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return "", errStatus(resp.StatusCode)
	}
	var out struct {
		Token string `json:"token"`
		Exp   int64  `json:"expires_at"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", err
	}
	copilotToken = out.Token
	copilotExpiry = time.Unix(out.Exp, 0).Add(-60 * time.Second)
	return copilotToken, nil
}

func (s *server) providerCall(p *provider, key, model, prompt string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	url := strings.TrimRight(p.BaseURL, "/")
	body := map[string]any{}
	headers := map[string]string{"Content-Type": "application/json"}

	switch p.Kind {
	case "anthropic":
		url += "/messages"
		headers["x-api-key"] = key
		headers["anthropic-version"] = "2023-06-01"
		body["model"] = model
		body["max_tokens"] = 32
		body["messages"] = []map[string]string{{"role": "user", "content": prompt}}
	case "copilot":
		tok, err := s.copilotBearer(key)
		if err != nil {
			return "", err
		}
		url += "/chat/completions"
		headers["Authorization"] = "Bearer " + tok
		headers["Copilot-Integration-Id"] = "vscode-chat"
		body["model"] = model
		body["max_tokens"] = 32
		body["messages"] = []map[string]string{{"role": "user", "content": prompt}}
	default:
		url += "/chat/completions"
		headers["Authorization"] = "Bearer " + key
		body["model"] = freeModel(p, model)
		body["max_tokens"] = 32
		body["messages"] = []map[string]string{{"role": "user", "content": prompt}}
	}

	raw, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(raw))
	if err != nil {
		return "", err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	payload, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
	if resp.StatusCode != 200 {
		return "", errStatus(resp.StatusCode)
	}
	return strings.TrimSpace(string(payload)), nil
}

func (s *server) registerProviders() {
	providers.load()
	seedFromEnv()

	s.mux.HandleFunc("/api/providers", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			writeErr(w, 405, "method not allowed")
			return
		}
		providers.mu.Lock()
		out := make([]provider, len(providerCatalog))
		copy(out, providerCatalog)
		for i := range out {
			st := providers.Items[out[i].ID]
			out[i].HasKey = st.Key != ""
			out[i].Model = st.Model
			if len(st.Key) > 6 {
				out[i].KeyHint = st.Key[:4] + "..." + st.Key[len(st.Key)-2:]
			}
		}
		providers.mu.Unlock()
		writeJSON(w, 200, map[string]any{"providers": out,
			"default": os.Getenv("HIVE_LLM_PROVIDER")})
	})

	s.mux.HandleFunc("/api/providers/", func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/providers/"), "/")
		p := findProvider(parts[0])
		if p == nil {
			writeErr(w, 404, "unknown provider")
			return
		}
		action := ""
		if len(parts) > 1 {
			action = parts[1]
		}

		if r.Method == "DELETE" {
			providers.mu.Lock()
			delete(providers.Items, p.ID)
			err := providers.save()
			providers.mu.Unlock()
			if err != nil {
				writeErr(w, 500, err.Error())
				return
			}
			writeJSON(w, 200, map[string]any{"ok": true})
			return
		}

		var in struct {
			Key   string `json:"key"`
			Model string `json:"model"`
		}
		if r.Method == "PUT" || r.Method == "POST" {
			if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
				writeErr(w, 400, "bad body")
				return
			}
		}

		providers.mu.Lock()
		st := providers.Items[p.ID]
		providers.mu.Unlock()

		key := in.Key
		if key == "" {
			key = st.Key
		}
		if key == "" {
			key = os.Getenv("HIVE_KEY_" + envID(p.ID))
		}
		model := in.Model
		if model == "" {
			model = st.Model
		}
		if model == "" && len(p.Models) > 0 {
			model = p.Models[0]
		}
		if key == "" {
			writeErr(w, 400, "api key required")
			return
		}

		if action == "test" {
			if _, err := s.providerCall(p, key, model, "Reply with: pong"); err != nil {
				writeErr(w, 502, "test failed: "+err.Error())
				return
			}
			writeJSON(w, 200, map[string]any{"ok": true, "model": freeModel(p, model)})
			return
		}

		if r.Method != "PUT" {
			writeErr(w, 405, "method not allowed")
			return
		}
		providers.mu.Lock()
		providers.Items[p.ID] = providerState{Key: key, Model: model}
		err := providers.save()
		providers.mu.Unlock()
		if err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "model": freeModel(p, model)})
	})
}
