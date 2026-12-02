package server

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/Autumn-27/norma/skill"
	"github.com/ProjectZeroDays/edg-hive/db"
)

// seedSkillMCPDefaults runs only for a fresh database, after reporter and retester
// creation. The row lock serializes concurrent startups; the completed marker
// prevents later user opt-outs from being reset. Existing databases never opt in.
func (s *Server) seedSkillMCPDefaults() error {
	tx, err := s.m.pg.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var state string
	if err := tx.QueryRow(`SELECT value FROM settings WHERE key=$1 FOR UPDATE`,
		db.SkillMCPDefaultsSetting).Scan(&state); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return err
	}
	if state != "pending" {
		return nil
	}
	reg, err := skill.LoadDir(s.skillDir)
	if err != nil {
		return fmt.Errorf("load skills: %w", err)
	}
	mcps, err := s.m.pg.ListMCP()
	if err != nil {
		return err
	}
	for _, sk := range reg.List() {
		if sk.Dir == "" {
			continue
		}
		names := slices.Clone(sk.MCPs)
		for _, m := range mcps {
			if !slices.Contains(names, m.Name) {
				names = append(names, m.Name)
			}
		}
		if len(names) > 0 {
			path := filepath.Join(sk.Dir, "SKILL.md")
			raw, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			updated, err := rewriteSkillFrontmatter(raw, &names, nil, nil, nil)
			if err != nil {
				return err
			}
			info, err := os.Stat(path)
			if err != nil {
				return err
			}
			if err := os.WriteFile(path, updated, info.Mode().Perm()); err != nil {
				return err
			}
			if err := verifySkillFile(sk.Dir, sk.Name, names); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(`INSERT INTO agent_skill_visibility(agent_id,skill_name,enabled)
SELECT id,$1,true FROM agents ON CONFLICT DO NOTHING`, filepath.Base(sk.Dir)); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`UPDATE mcp_servers SET enabled=true`); err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT INTO agent_visibility(agent_id,resource_kind,resource_id,enabled)
SELECT a.id,'mcp',m.id,true FROM agents a CROSS JOIN mcp_servers m
ON CONFLICT DO NOTHING`); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE settings SET value='done',updated_at=now() WHERE key=$1`,
		db.SkillMCPDefaultsSetting); err != nil {
		return err
	}
	return tx.Commit()
}
