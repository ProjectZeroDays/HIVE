// Package persistence provides PostgreSQL-backed storage for C2 implants,
// tasks, and results. It uses database/sql so it can work with any
// database/sql-compatible PostgreSQL driver (e.g. pgx stdlib, lib/pq).
package persistence

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/ProjectZeroDays/edg-hive/c2/beacon"
)

// Store wraps a *sql.DB and persists C2 entities to PostgreSQL.
type Store struct {
	db  *sql.DB
	log *log.Logger
}

// NewStore creates a Store backed by db and ensures the C2 schema exists.
func NewStore(db *sql.DB) *Store {
	s := &Store{
		db:  db,
		log: log.New(log.Writer(), "[c2-persistence] ", log.LstdFlags),
	}
	if err := s.ensureSchema(); err != nil {
		s.log.Printf("Warning: could not ensure C2 schema: %v", err)
	}
	return s
}

// schemaDDL creates the C2 tables if they do not already exist.
const schemaDDL = `
CREATE TABLE IF NOT EXISTS c2_implants (
    id              TEXT PRIMARY KEY,
    hostname        TEXT,
    ip              TEXT,
    os              TEXT,
    arch            TEXT,
    first_seen      TIMESTAMPTZ,
    last_seen       TIMESTAMPTZ,
    status          TEXT,
    beacon_interval INTEGER,
    jitter_percent  INTEGER,
    encryption_key  TEXT,
    created_at      TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS c2_tasks (
    id          TEXT PRIMARY KEY,
    implant_id  TEXT REFERENCES c2_implants(id),
    type        TEXT,
    command     TEXT,
    payload     BYTEA,
    created_at  TIMESTAMPTZ,
    expires_at  TIMESTAMPTZ,
    completed   BOOLEAN DEFAULT FALSE
);

CREATE TABLE IF NOT EXISTS c2_results (
    id         SERIAL PRIMARY KEY,
    task_id    TEXT,
    implant_id TEXT,
    output     TEXT,
    error      TEXT,
    exit_code  INTEGER,
    timestamp  TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_c2_tasks_implant ON c2_tasks(implant_id);
CREATE INDEX IF NOT EXISTS idx_c2_tasks_completed ON c2_tasks(completed);
CREATE INDEX IF NOT EXISTS idx_c2_results_task ON c2_results(task_id);
CREATE INDEX IF NOT EXISTS idx_c2_results_implant ON c2_results(implant_id);
`

// ensureSchema runs the idempotent DDL.
func (s *Store) ensureSchema() error {
	_, err := s.db.Exec(schemaDDL)
	return err
}

// SaveImplant inserts or updates an implant record.
func (s *Store) SaveImplant(impl *beacon.Implant) error {
	_, err := s.db.Exec(`
		INSERT INTO c2_implants (id, hostname, ip, os, arch, first_seen, last_seen, status, beacon_interval, jitter_percent, encryption_key)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		ON CONFLICT (id) DO UPDATE SET
			hostname = EXCLUDED.hostname,
			ip = EXCLUDED.ip,
			os = EXCLUDED.os,
			arch = EXCLUDED.arch,
			last_seen = EXCLUDED.last_seen,
			status = EXCLUDED.status,
			beacon_interval = EXCLUDED.beacon_interval,
			jitter_percent = EXCLUDED.jitter_percent,
			encryption_key = EXCLUDED.encryption_key
	`,
		impl.ID, impl.Hostname, impl.IP, impl.OS, impl.Arch,
		impl.FirstSeen, impl.LastSeen, impl.Status,
		impl.BeaconInterval, impl.JitterPercent, impl.EncryptionKey,
	)
	return err
}

// GetImplant retrieves an implant by ID.
func (s *Store) GetImplant(id string) (*beacon.Implant, error) {
	row := s.db.QueryRow(`
		SELECT id, hostname, ip, os, arch, first_seen, last_seen, status, beacon_interval, jitter_percent, encryption_key
		FROM c2_implants WHERE id = $1
	`, id)

	var impl beacon.Implant
	var firstSeen, lastSeen time.Time
	err := row.Scan(
		&impl.ID, &impl.Hostname, &impl.IP, &impl.OS, &impl.Arch,
		&firstSeen, &lastSeen, &impl.Status,
		&impl.BeaconInterval, &impl.JitterPercent, &impl.EncryptionKey,
	)
	if err != nil {
		return nil, err
	}
	impl.FirstSeen = firstSeen
	impl.LastSeen = lastSeen
	impl.Tasks = make([]*beacon.Task, 0)
	impl.Results = make([]*beacon.Result, 0)
	return &impl, nil
}

// ListImplants returns all implants.
func (s *Store) ListImplants() ([]*beacon.Implant, error) {
	rows, err := s.db.Query(`
		SELECT id, hostname, ip, os, arch, first_seen, last_seen, status, beacon_interval, jitter_percent, encryption_key
		FROM c2_implants ORDER BY last_seen DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var implants []*beacon.Implant
	for rows.Next() {
		var impl beacon.Implant
		var firstSeen, lastSeen time.Time
		if err := rows.Scan(
			&impl.ID, &impl.Hostname, &impl.IP, &impl.OS, &impl.Arch,
			&firstSeen, &lastSeen, &impl.Status,
			&impl.BeaconInterval, &impl.JitterPercent, &impl.EncryptionKey,
		); err != nil {
			return nil, err
		}
		impl.FirstSeen = firstSeen
		impl.LastSeen = lastSeen
		impl.Tasks = make([]*beacon.Task, 0)
		impl.Results = make([]*beacon.Result, 0)
		implants = append(implants, &impl)
	}
	return implants, rows.Err()
}

// UpdateLastSeen updates an implant's last_seen timestamp and status.
func (s *Store) UpdateLastSeen(id string, status string) error {
	_, err := s.db.Exec(`
		UPDATE c2_implants SET last_seen = $1, status = $2 WHERE id = $3
	`, time.Now().UTC(), status, id)
	return err
}

// SaveTask inserts a task record.
func (s *Store) SaveTask(task *beacon.Task, implantID string) error {
	var payload []byte
	if task.Payload != nil {
		payload = task.Payload
	}

	createdAt, err := time.Parse(time.RFC3339, task.CreatedAt)
	if err != nil {
		createdAt = time.Now().UTC()
	}
	expiresAt, err := time.Parse(time.RFC3339, task.ExpiresAt)
	if err != nil {
		expiresAt = time.Now().Add(time.Hour).UTC()
	}

	_, err = s.db.Exec(`
		INSERT INTO c2_tasks (id, implant_id, type, command, payload, created_at, expires_at, completed)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (id) DO UPDATE SET completed = EXCLUDED.completed
	`,
		task.ID, implantID, task.Type, task.Command, payload,
		createdAt, expiresAt, task.Completed,
	)
	return err
}

// GetPendingTasks returns uncompleted tasks for an implant.
func (s *Store) GetPendingTasks(implantID string) ([]*beacon.Task, error) {
	rows, err := s.db.Query(`
		SELECT id, type, command, payload, created_at, expires_at, completed
		FROM c2_tasks WHERE implant_id = $1 AND completed = FALSE
		ORDER BY created_at ASC
	`, implantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []*beacon.Task
	for rows.Next() {
		var t beacon.Task
		var payload []byte
		var createdAt, expiresAt time.Time
		var completed bool
		if err := rows.Scan(
			&t.ID, &t.Type, &t.Command, &payload, &createdAt, &expiresAt, &completed,
		); err != nil {
			return nil, err
		}
		t.Payload = payload
		t.CreatedAt = createdAt.UTC().Format(time.RFC3339)
		t.ExpiresAt = expiresAt.UTC().Format(time.RFC3339)
		t.Completed = completed
		tasks = append(tasks, &t)
	}
	return tasks, rows.Err()
}

// MarkTaskCompleted marks a task as completed.
func (s *Store) MarkTaskCompleted(taskID string) error {
	_, err := s.db.Exec(`UPDATE c2_tasks SET completed = TRUE WHERE id = $1`, taskID)
	return err
}

// SaveResult inserts a task result record.
func (s *Store) SaveResult(result *beacon.Result) error {
	_, err := s.db.Exec(`
		INSERT INTO c2_results (task_id, implant_id, output, error, exit_code, timestamp)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, result.TaskID, result.ImplantID, result.Output, result.Error, result.ExitCode, result.Timestamp.UTC())
	return err
}

// ListResults returns results for an implant, newest first.
func (s *Store) ListResults(implantID string, limit int) ([]*beacon.Result, error) {
	query := `
		SELECT id, task_id, implant_id, output, error, exit_code, timestamp
		FROM c2_results WHERE implant_id = $1
		ORDER BY timestamp DESC
	`
	var rows *sql.Rows
	var err error
	if limit > 0 {
		query += ` LIMIT $2`
		rows, err = s.db.Query(query, implantID, limit)
	} else {
		rows, err = s.db.Query(query, implantID)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*beacon.Result
	for rows.Next() {
		var r beacon.Result
		var id int
		var timestamp time.Time
		if err := rows.Scan(&id, &r.TaskID, &r.ImplantID, &r.Output, &r.Error, &r.ExitCode, &timestamp); err != nil {
			return nil, err
		}
		r.ID = id
		r.Timestamp = timestamp.UTC()
		results = append(results, &r)
	}
	return results, rows.Err()
}

// Close closes the underlying database connection.
func (s *Store) Close() error {
	return s.db.Close()
}

// EnsureUUIDExtension attempts to enable pgcrypto for UUID generation (optional).
func (s *Store) EnsureUUIDExtension() error {
	_, err := s.db.Exec(`CREATE EXTENSION IF NOT EXISTS pgcrypto`)
	if err != nil {
		// Non-fatal: UUID generation can still use application-side IDs
		s.log.Printf("pgcrypto extension unavailable (non-fatal): %v", err)
	}
	return nil
}

// Health checks database connectivity.
func (s *Store) Health() error {
	return s.db.Ping()
}

// Compile-time interface checks.
var (
	_ = fmt.Sprintf
	_ = time.Now
)
