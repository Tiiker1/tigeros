// Package sqlite provides the single-file persistent store used by TigerOS.
// It implements store.Store using an embedded SQLite database (no external DB server).
package sqlite

import (
	"context"
	"database/sql"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/Tiiker1/tigeros/internal/store"
	"modernc.org/sqlite"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// timeFormat is fixed-width so TEXT timestamps sort chronologically.
const timeFormat = "2006-01-02T15:04:05.000000000Z07:00"

type Store struct {
	db *sql.DB
}

func New(ctx context.Context, path string) (*Store, error) {
	if strings.TrimSpace(path) == "" {
		return nil, fmt.Errorf("sqlite path is required")
	}
	if path != ":memory:" {
		dir := filepath.Dir(path)
		if err := os.MkdirAll(dir, 0o750); err != nil {
			return nil, fmt.Errorf("create database directory: %w", err)
		}
	}

	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open sqlite database: %w", err)
	}
	// A single connection keeps PRAGMAs (notably foreign_keys) consistent and
	// avoids write-lock contention on this single-node appliance.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	s := &Store{db: db}
	for _, pragma := range []string{
		`PRAGMA foreign_keys = ON`,
		`PRAGMA busy_timeout = 5000`,
		`PRAGMA journal_mode = WAL`,
	} {
		if _, err := db.ExecContext(ctx, pragma); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("apply %s: %w", pragma, err)
		}
	}
	if err := s.Migrate(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) Ping(ctx context.Context) error {
	return s.db.PingContext(ctx)
}

func (s *Store) Migrate(ctx context.Context) error {
	entries, err := migrationsFS.ReadDir("migrations")
	if err != nil {
		return fmt.Errorf("read migrations: %w", err)
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin migration tx: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (version INTEGER PRIMARY KEY, applied_at TEXT NOT NULL)`); err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}

	rows, err := tx.QueryContext(ctx, `SELECT version FROM schema_migrations`)
	if err != nil {
		return fmt.Errorf("list migrations: %w", err)
	}
	applied := map[int]bool{}
	for rows.Next() {
		var v int
		if err := rows.Scan(&v); err != nil {
			_ = rows.Close()
			return fmt.Errorf("scan migration version: %w", err)
		}
		applied[v] = true
	}
	_ = rows.Close()
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate migrations: %w", err)
	}

	for i, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".sql") {
			continue
		}
		version := i + 1
		if applied[version] {
			continue
		}
		b, err := migrationsFS.ReadFile("migrations/" + e.Name())
		if err != nil {
			return fmt.Errorf("read migration %s: %w", e.Name(), err)
		}
		sqlText := extractUp(string(b))
		if strings.TrimSpace(sqlText) == "" {
			return fmt.Errorf("migration %s has no Up section", e.Name())
		}
		if _, err := tx.ExecContext(ctx, sqlText); err != nil {
			return fmt.Errorf("apply migration %s: %w", e.Name(), err)
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO schema_migrations (version, applied_at) VALUES (?, ?)`, version, formatTime(time.Now().UTC())); err != nil {
			return fmt.Errorf("record migration %s: %w", e.Name(), err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit migrations: %w", err)
	}
	return nil
}

func extractUp(s string) string {
	const up = "-- +goose Up"
	const down = "-- +goose Down"
	if idx := strings.Index(s, up); idx >= 0 {
		s = s[idx+len(up):]
	}
	if idx := strings.Index(s, down); idx >= 0 {
		s = s[:idx]
	}
	return strings.TrimSpace(s)
}

func formatTime(t time.Time) string {
	return t.UTC().Format(timeFormat)
}

func parseTime(s string) (time.Time, error) {
	return time.Parse(time.RFC3339Nano, s)
}

func parseTimePtr(ns sql.NullString) (*time.Time, error) {
	if !ns.Valid || ns.String == "" {
		return nil, nil
	}
	t, err := parseTime(ns.String)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (s *Store) CreateUser(ctx context.Context, u store.User) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO users (id, email, password_hash, role, created_at) VALUES (?,?,?,?,?)`,
		u.ID, strings.ToLower(strings.TrimSpace(u.Email)), u.PasswordHash, string(u.Role), formatTime(u.CreatedAt))
	if isUniqueViolation(err) {
		return store.ErrAlreadyExists
	}
	return wrapErr("create user", err)
}

func (s *Store) GetUserByEmail(ctx context.Context, email string) (store.User, error) {
	return s.scanUser(s.db.QueryRowContext(ctx,
		`SELECT id, email, password_hash, role, created_at FROM users WHERE email=?`,
		strings.ToLower(strings.TrimSpace(email))))
}

func (s *Store) GetUserByID(ctx context.Context, id string) (store.User, error) {
	return s.scanUser(s.db.QueryRowContext(ctx,
		`SELECT id, email, password_hash, role, created_at FROM users WHERE id=?`, id))
}

func (s *Store) scanUser(row *sql.Row) (store.User, error) {
	var u store.User
	var role, created string
	err := row.Scan(&u.ID, &u.Email, &u.PasswordHash, &role, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return store.User{}, store.ErrNotFound
	}
	if err != nil {
		return store.User{}, fmt.Errorf("scan user: %w", err)
	}
	u.Role = store.Role(role)
	u.CreatedAt, err = parseTime(created)
	if err != nil {
		return store.User{}, fmt.Errorf("parse user created_at: %w", err)
	}
	return u, nil
}

func (s *Store) ListUsers(ctx context.Context) ([]store.User, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, email, password_hash, role, created_at FROM users ORDER BY created_at ASC`)
	if err != nil {
		return nil, wrapErr("list users", err)
	}
	defer rows.Close()
	var out []store.User
	for rows.Next() {
		var u store.User
		var role, created string
		if err := rows.Scan(&u.ID, &u.Email, &u.PasswordHash, &role, &created); err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		u.Role = store.Role(role)
		u.CreatedAt, err = parseTime(created)
		if err != nil {
			return nil, fmt.Errorf("parse user created_at: %w", err)
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func (s *Store) CountUsers(ctx context.Context) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users`).Scan(&n)
	return n, wrapErr("count users", err)
}

func (s *Store) CreateSession(ctx context.Context, sess store.Session) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO sessions (token_hash, user_id, expires_at, revoked_at, created_at, last_seen_at) VALUES (?,?,?,?,?,?)`,
		sess.TokenHash, sess.UserID, formatTime(sess.ExpiresAt), nullableTime(sess.RevokedAt),
		formatTime(sess.CreatedAt), formatTime(sess.LastSeenAt))
	if isUniqueViolation(err) {
		return store.ErrAlreadyExists
	}
	return wrapErr("create session", err)
}

func nullableTime(t *time.Time) any {
	if t == nil {
		return nil
	}
	return formatTime(*t)
}

func (s *Store) GetSession(ctx context.Context, tokenHash string) (store.Session, error) {
	var sess store.Session
	var expires, created, lastSeen string
	var revoked sql.NullString
	err := s.db.QueryRowContext(ctx,
		`SELECT token_hash, user_id, expires_at, revoked_at, created_at, last_seen_at FROM sessions WHERE token_hash=?`,
		tokenHash).Scan(&sess.TokenHash, &sess.UserID, &expires, &revoked, &created, &lastSeen)
	if errors.Is(err, sql.ErrNoRows) {
		return store.Session{}, store.ErrNotFound
	}
	if err != nil {
		return store.Session{}, fmt.Errorf("scan session: %w", err)
	}
	if sess.ExpiresAt, err = parseTime(expires); err != nil {
		return store.Session{}, fmt.Errorf("parse expires_at: %w", err)
	}
	if sess.RevokedAt, err = parseTimePtr(revoked); err != nil {
		return store.Session{}, fmt.Errorf("parse revoked_at: %w", err)
	}
	if sess.CreatedAt, err = parseTime(created); err != nil {
		return store.Session{}, fmt.Errorf("parse created_at: %w", err)
	}
	if sess.LastSeenAt, err = parseTime(lastSeen); err != nil {
		return store.Session{}, fmt.Errorf("parse last_seen_at: %w", err)
	}
	return sess, nil
}

func (s *Store) RevokeSession(ctx context.Context, tokenHash string, at time.Time) error {
	tag, err := s.db.ExecContext(ctx,
		`UPDATE sessions SET revoked_at=? WHERE token_hash=? AND revoked_at IS NULL`,
		formatTime(at), tokenHash)
	if err != nil {
		return wrapErr("revoke session", err)
	}
	n, err := tag.RowsAffected()
	if err != nil {
		return wrapErr("revoke session rows", err)
	}
	if n == 0 {
		_, err := s.GetSession(ctx, tokenHash)
		return err
	}
	return nil
}

func (s *Store) TouchSession(ctx context.Context, tokenHash string, at time.Time) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE sessions SET last_seen_at=? WHERE token_hash=?`, formatTime(at), tokenHash)
	return wrapErr("touch session", err)
}

func (s *Store) CreateApp(ctx context.Context, a store.App) error {
	envJSON, err := json.Marshal(a.Env)
	if err != nil {
		return fmt.Errorf("marshal app env: %w", err)
	}
	_, err = s.db.ExecContext(ctx,
		`INSERT INTO apps (id, owner_id, name, image, env, cpu_millis, memory_mb, restart_policy, desired_state, runtime_id, created_at, updated_at)
		 VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`,
		a.ID, a.OwnerID, a.Name, a.Image, string(envJSON), a.CPUMillis, a.MemoryMB,
		a.RestartPolicy, a.DesiredState, a.RuntimeID, formatTime(a.CreatedAt), formatTime(a.UpdatedAt))
	if isUniqueViolation(err) {
		return store.ErrAlreadyExists
	}
	return wrapErr("create app", err)
}

func (s *Store) UpdateApp(ctx context.Context, a store.App) error {
	envJSON, err := json.Marshal(a.Env)
	if err != nil {
		return fmt.Errorf("marshal app env: %w", err)
	}
	tag, err := s.db.ExecContext(ctx,
		`UPDATE apps SET name=?, image=?, env=?, cpu_millis=?, memory_mb=?, restart_policy=?, desired_state=?, runtime_id=?, updated_at=? WHERE id=?`,
		a.Name, a.Image, string(envJSON), a.CPUMillis, a.MemoryMB, a.RestartPolicy,
		a.DesiredState, a.RuntimeID, formatTime(a.UpdatedAt), a.ID)
	if err != nil {
		return wrapErr("update app", err)
	}
	n, err := tag.RowsAffected()
	if err != nil {
		return wrapErr("update app rows", err)
	}
	if n == 0 {
		return store.ErrNotFound
	}
	return nil
}

func (s *Store) DeleteApp(ctx context.Context, id string) error {
	tag, err := s.db.ExecContext(ctx, `DELETE FROM apps WHERE id=?`, id)
	if err != nil {
		return wrapErr("delete app", err)
	}
	n, err := tag.RowsAffected()
	if err != nil {
		return wrapErr("delete app rows", err)
	}
	if n == 0 {
		return store.ErrNotFound
	}
	return nil
}

func (s *Store) GetApp(ctx context.Context, id string) (store.App, error) {
	return s.scanApp(s.db.QueryRowContext(ctx,
		`SELECT id, owner_id, name, image, env, cpu_millis, memory_mb, restart_policy, desired_state, runtime_id, created_at, updated_at FROM apps WHERE id=?`,
		id))
}

func (s *Store) scanApp(row *sql.Row) (store.App, error) {
	var a store.App
	var envJSON, created, updated string
	err := row.Scan(&a.ID, &a.OwnerID, &a.Name, &a.Image, &envJSON, &a.CPUMillis,
		&a.MemoryMB, &a.RestartPolicy, &a.DesiredState, &a.RuntimeID, &created, &updated)
	if errors.Is(err, sql.ErrNoRows) {
		return store.App{}, store.ErrNotFound
	}
	if err != nil {
		return store.App{}, fmt.Errorf("scan app: %w", err)
	}
	if err := json.Unmarshal([]byte(envJSON), &a.Env); err != nil {
		return store.App{}, fmt.Errorf("parse app env: %w", err)
	}
	if a.Env == nil {
		a.Env = map[string]string{}
	}
	if a.CreatedAt, err = parseTime(created); err != nil {
		return store.App{}, fmt.Errorf("parse app created_at: %w", err)
	}
	if a.UpdatedAt, err = parseTime(updated); err != nil {
		return store.App{}, fmt.Errorf("parse app updated_at: %w", err)
	}
	return a, nil
}

func (s *Store) ListApps(ctx context.Context) ([]store.App, error) {
	return s.queryApps(ctx,
		`SELECT id, owner_id, name, image, env, cpu_millis, memory_mb, restart_policy, desired_state, runtime_id, created_at, updated_at FROM apps ORDER BY created_at DESC`)
}

func (s *Store) ListAppsByOwner(ctx context.Context, ownerID string) ([]store.App, error) {
	return s.queryApps(ctx,
		`SELECT id, owner_id, name, image, env, cpu_millis, memory_mb, restart_policy, desired_state, runtime_id, created_at, updated_at FROM apps WHERE owner_id=? ORDER BY created_at DESC`,
		ownerID)
}

func (s *Store) queryApps(ctx context.Context, query string, args ...any) ([]store.App, error) {
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, wrapErr("list apps", err)
	}
	defer rows.Close()
	var out []store.App
	for rows.Next() {
		var a store.App
		var envJSON, created, updated string
		if err := rows.Scan(&a.ID, &a.OwnerID, &a.Name, &a.Image, &envJSON, &a.CPUMillis,
			&a.MemoryMB, &a.RestartPolicy, &a.DesiredState, &a.RuntimeID, &created, &updated); err != nil {
			return nil, fmt.Errorf("scan app: %w", err)
		}
		if err := json.Unmarshal([]byte(envJSON), &a.Env); err != nil {
			return nil, fmt.Errorf("parse app env: %w", err)
		}
		if a.Env == nil {
			a.Env = map[string]string{}
		}
		if a.CreatedAt, err = parseTime(created); err != nil {
			return nil, fmt.Errorf("parse app created_at: %w", err)
		}
		if a.UpdatedAt, err = parseTime(updated); err != nil {
			return nil, fmt.Errorf("parse app updated_at: %w", err)
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (s *Store) CreateDeployment(ctx context.Context, d store.Deployment) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO deployments (id, app_id, actor_id, action, status, error, created_at) VALUES (?,?,?,?,?,?,?)`,
		d.ID, d.AppID, d.ActorID, d.Action, d.Status, d.Error, formatTime(d.CreatedAt))
	return wrapErr("create deployment", err)
}

func (s *Store) ListDeploymentsByApp(ctx context.Context, appID string) ([]store.Deployment, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, app_id, actor_id, action, status, error, created_at FROM deployments WHERE app_id=? ORDER BY created_at DESC`,
		appID)
	if err != nil {
		return nil, wrapErr("list deployments", err)
	}
	defer rows.Close()
	var out []store.Deployment
	for rows.Next() {
		var d store.Deployment
		var created string
		if err := rows.Scan(&d.ID, &d.AppID, &d.ActorID, &d.Action, &d.Status, &d.Error, &created); err != nil {
			return nil, fmt.Errorf("scan deployment: %w", err)
		}
		if d.CreatedAt, err = parseTime(created); err != nil {
			return nil, fmt.Errorf("parse deployment created_at: %w", err)
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (s *Store) CreateAuditEvent(ctx context.Context, e store.AuditEvent) error {
	metaJSON, err := json.Marshal(e.Metadata)
	if err != nil {
		return fmt.Errorf("marshal audit metadata: %w", err)
	}
	_, err = s.db.ExecContext(ctx,
		`INSERT INTO audit_events (id, actor_id, action, target_type, target_id, metadata, ip, request_id, created_at)
		 VALUES (?,?,?,?,?,?,?,?,?)`,
		e.ID, e.ActorID, e.Action, e.TargetType, e.TargetID, string(metaJSON), e.IP, e.RequestID, formatTime(e.CreatedAt))
	return wrapErr("create audit event", err)
}

func (s *Store) ListAuditEvents(ctx context.Context, limit int) ([]store.AuditEvent, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, actor_id, action, target_type, target_id, metadata, ip, request_id, created_at FROM audit_events ORDER BY created_at DESC LIMIT ?`,
		limit)
	if err != nil {
		return nil, wrapErr("list audit events", err)
	}
	defer rows.Close()
	var out []store.AuditEvent
	for rows.Next() {
		var e store.AuditEvent
		var actorID, metaJSON, created sql.NullString
		if err := rows.Scan(&e.ID, &actorID, &e.Action, &e.TargetType, &e.TargetID, &metaJSON, &e.IP, &e.RequestID, &created); err != nil {
			return nil, fmt.Errorf("scan audit event: %w", err)
		}
		if actorID.Valid && actorID.String != "" {
			v := actorID.String
			e.ActorID = &v
		}
		if metaJSON.Valid && metaJSON.String != "" {
			if err := json.Unmarshal([]byte(metaJSON.String), &e.Metadata); err != nil {
				return nil, fmt.Errorf("parse audit metadata: %w", err)
			}
		}
		if e.Metadata == nil {
			e.Metadata = map[string]string{}
		}
		if created.Valid {
			if e.CreatedAt, err = parseTime(created.String); err != nil {
				return nil, fmt.Errorf("parse audit created_at: %w", err)
			}
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func wrapErr(op string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", op, err)
}

func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	var dbErr *sqlite.Error
	if errors.As(err, &dbErr) {
		// SQLITE_CONSTRAINT_UNIQUE (2067) and SQLITE_CONSTRAINT_PRIMARYKEY (1555).
		code := dbErr.Code()
		if code == 2067 || code == 1555 {
			return true
		}
	}
	return strings.Contains(err.Error(), "UNIQUE constraint failed")
}
