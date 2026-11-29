package server

// hive-providers: materialise one LLM profile from the environment at boot.
// The env path in agent.FromEnv already boots the engine, but it produces a
// config with no profile row - invisible in the LLM page and impossible to
// edit or clear from the UI. This turns that bootstrap into a normal profile.
// A profile already in the DB always wins.

import (
	"log"
	"os"
	"strings"

	"github.com/ProjectZeroDays/edg-hive/db"
)

// seedFormat maps HIVE_LLM_PROVIDER onto a stored profile format. The value is
// already a wire format (the wizard writes "openai"/"anthropic", never a
// provider id), so this only whitelists and defaults.
func seedFormat() string {
	switch v := strings.ToLower(strings.TrimSpace(os.Getenv("HIVE_LLM_PROVIDER"))); v {
	case "openai", "openai-responses", "ollama":
		return v
	}
	return "anthropic"
}

// seedProfileFromEnv creates and activates one profile from HIVE_LLM_* when the
// DB has no active profile. Best-effort: every failure is logged, never fatal,
// because the env fallback in New() still yields a working engine.
func (s *Server) seedProfileFromEnv() {
	if s.m == nil || s.m.pg == nil {
		return
	}
	if active, err := s.m.pg.ActiveProfile(); err == nil && active != nil {
		return
	}
	id := strings.ToLower(strings.TrimSpace(os.Getenv("HIVE_LLM_PROVIDER_ID")))
	if id == "" {
		id = strings.ToLower(strings.TrimSpace(os.Getenv("HIVE_LLM_PROVIDER")))
	}
	if id == "" {
		return
	}
	format := seedFormat()
	model := strings.TrimSpace(os.Getenv("HIVE_LLM_MODEL"))
	if model == "" {
		log.Printf("[llm-seed] %q: HIVE_LLM_MODEL is empty, not seeding", id)
		return
	}
	key := os.Getenv("HIVE_KEY_" + strings.ToUpper(strings.ReplaceAll(id, "-", "_")))
	if key == "" {
		switch format {
		case "ollama":
		case "anthropic":
			key = os.Getenv("ANTHROPIC_API_KEY")
		default:
			key = os.Getenv("OPENAI_API_KEY")
		}
	}
	if key == "" && format != "ollama" {
		log.Printf("[llm-seed] %q: no API key in the environment, not seeding", id)
		return
	}
	base := strings.TrimRight(strings.TrimSpace(os.Getenv("HIVE_LLM_BASE_URL")), "/")

	newID, err := s.m.pg.SaveProfile(&db.LLMProfile{
		Name:      "default",
		Format:    format,
		Model:     model,
		BaseURL:   base,
		Proxy:     strings.TrimSpace(os.Getenv("HIVE_LLM_PROXY")),
		APIKey:    key,
		IsDefault: true,
		Streaming: true,
		Priority:  100,
	})
	if err != nil {
		log.Printf("[llm-seed] %q: save profile: %v", id, err)
		return
	}
	if err := s.m.pg.SetActiveProfile(newID); err != nil {
		log.Printf("[llm-seed] %q: activate profile: %v", id, err)
		return
	}
	log.Printf("[llm-seed] seeded profile %q from .env (%s / %s)", id, format, model)
}
