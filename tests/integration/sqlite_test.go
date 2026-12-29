package integration

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/Tiiker1/tigeros/internal/id"
	"github.com/Tiiker1/tigeros/internal/store"
	"github.com/Tiiker1/tigeros/internal/store/sqlite"
)

// TestSQLiteFilePersistence verifies that state survives closing and reopening
// the database file, which is what happens on service restart.
func TestSQLiteFilePersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state", "tigeros.db")
	ctx := context.Background()

	st, err := sqlite.New(ctx, path)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	now := time.Now().UTC()
	u := store.User{ID: id.New(), Email: "admin@example.com", PasswordHash: "hash", Role: store.RoleAdmin, CreatedAt: now}
	if err := st.CreateUser(ctx, u); err != nil {
		t.Fatalf("create user: %v", err)
	}
	app := store.App{
		ID: id.New(), OwnerID: u.ID, Name: "bot", Image: "alpine:3.20",
		CPUMillis: 100, MemoryMB: 64, RestartPolicy: "unless-stopped",
		DesiredState: "stopped", CreatedAt: now, UpdatedAt: now,
	}
	if err := st.CreateApp(ctx, app); err != nil {
		t.Fatalf("create app: %v", err)
	}
	if err := st.Close(); err != nil {
		t.Fatalf("close db: %v", err)
	}

	reopened, err := sqlite.New(ctx, path)
	if err != nil {
		t.Fatalf("reopen db: %v", err)
	}
	defer reopened.Close()
	got, err := reopened.GetApp(ctx, app.ID)
	if err != nil {
		t.Fatalf("get app after reopen: %v", err)
	}
	if got.Name != "bot" || got.OwnerID != u.ID {
		t.Fatalf("unexpected app after reopen: %+v", got)
	}
	count, err := reopened.CountUsers(ctx)
	if err != nil || count != 1 {
		t.Fatalf("count users after reopen: %d, %v", count, err)
	}
}
