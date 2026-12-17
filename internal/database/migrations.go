package database

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

var migrationNamePattern = regexp.MustCompile(`^([0-9]{4})_([a-z0-9_]+)\.(up|down)\.sql$`)

// migrationLockID is the advisory lock key used to serialize schema migrations.
const migrationLockID = int64(0x54696765724f53)

// Migration is a versioned pair of SQL files.
type Migration struct {
	Version int
	Name    string
	Up      string
	Down    string
}

// MigrateUp applies all pending migrations.
func MigrateUp(ctx context.Context, db *sql.DB) error {
	migrations, err := loadMigrations()
	if err != nil {
		return err
	}

	return withMigrationLock(ctx, db, func(ctx context.Context) error {
		if err := ensureMigrationTable(ctx, db); err != nil {
			return err
		}

		current, err := currentVersion(ctx, db)
		if err != nil {
			return err
		}

		for _, migration := range migrations {
			if migration.Version <= current {
				continue
			}
			if err := applyUp(ctx, db, migration); err != nil {
				return fmt.Errorf("apply migration %04d_%s: %w", migration.Version, migration.Name, err)
			}
		}
		return nil
	})
}

// MigrateDown rolls migrations back until targetVersion remains applied.
// A target of 0 rolls back every migration.
func MigrateDown(ctx context.Context, db *sql.DB, targetVersion int) error {
	if targetVersion < 0 {
		return fmt.Errorf("target version must be >= 0")
	}

	migrations, err := loadMigrations()
	if err != nil {
		return err
	}

	return withMigrationLock(ctx, db, func(ctx context.Context) error {
		if err := ensureMigrationTable(ctx, db); err != nil {
			return err
		}

		current, err := currentVersion(ctx, db)
		if err != nil {
			return err
		}

		for index := len(migrations) - 1; index >= 0; index-- {
			migration := migrations[index]
			if migration.Version <= targetVersion || migration.Version > current {
				continue
			}
			if err := applyDown(ctx, db, migration); err != nil {
				return fmt.Errorf("rollback migration %04d_%s: %w", migration.Version, migration.Name, err)
			}
		}
		return nil
	})
}

// CurrentVersion returns the highest applied migration version, or 0 if none are applied.
func CurrentVersion(ctx context.Context, db *sql.DB) (int, error) {
	if err := ensureMigrationTable(ctx, db); err != nil {
		return 0, err
	}
	return currentVersion(ctx, db)
}

func loadMigrations() ([]Migration, error) {
	entries, err := migrationFiles.ReadDir("migrations")
	if err != nil {
		return nil, fmt.Errorf("read migrations: %w", err)
	}

	byVersion := make(map[int]*Migration)

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		matches := migrationNamePattern.FindStringSubmatch(entry.Name())
		if matches == nil {
			return nil, fmt.Errorf("invalid migration filename %q", entry.Name())
		}

		version, err := strconv.Atoi(matches[1])
		if err != nil {
			return nil, fmt.Errorf("invalid migration version in %q: %w", entry.Name(), err)
		}

		content, err := migrationFiles.ReadFile("migrations/" + entry.Name())
		if err != nil {
			return nil, fmt.Errorf("read migration %q: %w", entry.Name(), err)
		}
		if strings.TrimSpace(string(content)) == "" {
			return nil, fmt.Errorf("migration %q is empty", entry.Name())
		}

		migration := byVersion[version]
		if migration == nil {
			migration = &Migration{Version: version, Name: matches[2]}
			byVersion[version] = migration
		}
		if migration.Name != matches[2] {
			return nil, fmt.Errorf("migration version %04d has conflicting names", version)
		}

		switch matches[3] {
		case "up":
			migration.Up = string(content)
		case "down":
			migration.Down = string(content)
		}
	}

	migrations := make([]Migration, 0, len(byVersion))
	for _, migration := range byVersion {
		if strings.TrimSpace(migration.Up) == "" || strings.TrimSpace(migration.Down) == "" {
			return nil, fmt.Errorf("migration %04d_%s must have both up and down files", migration.Version, migration.Name)
		}
		migrations = append(migrations, *migration)
	}

	sort.Slice(migrations, func(i, j int) bool {
		return migrations[i].Version < migrations[j].Version
	})

	if len(migrations) == 0 {
		return nil, fmt.Errorf("no migrations found")
	}

	return migrations, nil
}

func withMigrationLock(ctx context.Context, db *sql.DB, fn func(context.Context) error) error {
	conn, err := db.Conn(ctx)
	if err != nil {
		return fmt.Errorf("acquire migration connection: %w", err)
	}
	defer func() {
		if _, unlockErr := conn.ExecContext(context.Background(), `SELECT pg_advisory_unlock($1)`, migrationLockID); unlockErr != nil {
			// The lock is released when the connection closes; no secret data is logged.
			_ = unlockErr
		}
		_ = conn.Close()
	}()

	if _, err := conn.ExecContext(ctx, `SELECT pg_advisory_lock($1)`, migrationLockID); err != nil {
		return fmt.Errorf("acquire migration lock: %w", err)
	}

	return fn(ctx)
}

func ensureMigrationTable(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version BIGINT PRIMARY KEY,
			name TEXT NOT NULL,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)
	`)
	if err != nil {
		return fmt.Errorf("ensure schema_migrations table: %w", err)
	}
	return nil
}

func currentVersion(ctx context.Context, db *sql.DB) (int, error) {
	var version sql.NullInt64
	if err := db.QueryRowContext(ctx, `SELECT max(version) FROM schema_migrations`).Scan(&version); err != nil {
		return 0, fmt.Errorf("read migration version: %w", err)
	}
	if !version.Valid {
		return 0, nil
	}
	return int(version.Int64), nil
}

func applyUp(ctx context.Context, db *sql.DB, migration Migration) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, migration.Up); err != nil {
		return fmt.Errorf("execute up SQL: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO schema_migrations (version, name) VALUES ($1, $2)
	`, migration.Version, migration.Name); err != nil {
		return fmt.Errorf("record migration: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit migration: %w", err)
	}
	return nil
}

func applyDown(ctx context.Context, db *sql.DB, migration Migration) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, migration.Down); err != nil {
		return fmt.Errorf("execute down SQL: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM schema_migrations WHERE version = $1`, migration.Version); err != nil {
		return fmt.Errorf("remove migration record: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit rollback: %w", err)
	}
	return nil
}
