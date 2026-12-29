package sqlite

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/Tiiker1/tigeros/internal/id"
	"github.com/Tiiker1/tigeros/internal/store"
)

func openTestStore(t *testing.T) *Store {
	t.Helper()
	st, err := New(context.Background(), filepath.Join(t.TempDir(), "tigeros.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

func testUser(t *testing.T, st *Store, email string) store.User {
	t.Helper()
	u := store.User{
		ID:           id.New(),
		Email:        email,
		PasswordHash: "hash",
		Role:         store.RoleAdmin,
		CreatedAt:    time.Now().UTC(),
	}
	if err := st.CreateUser(context.Background(), u); err != nil {
		t.Fatalf("create user: %v", err)
	}
	return u
}

func TestMigrationsAreIdempotent(t *testing.T) {
	st := openTestStore(t)
	ctx := context.Background()
	for i := 0; i < 3; i++ {
		if err := st.Migrate(ctx); err != nil {
			t.Fatalf("migrate #%d: %v", i+1, err)
		}
	}
	if err := st.Ping(ctx); err != nil {
		t.Fatalf("ping: %v", err)
	}
}

func TestUsersAndUniqueness(t *testing.T) {
	st := openTestStore(t)
	ctx := context.Background()
	u := testUser(t, st, "Admin@Example.com")

	byEmail, err := st.GetUserByEmail(ctx, "admin@example.com")
	if err != nil || byEmail.ID != u.ID {
		t.Fatalf("get by email: %+v, %v", byEmail, err)
	}
	byID, err := st.GetUserByID(ctx, u.ID)
	if err != nil || byID.Email != "admin@example.com" {
		t.Fatalf("get by id: %+v, %v", byID, err)
	}
	dup := u
	dup.ID = id.New()
	if err := st.CreateUser(ctx, dup); !errors.Is(err, store.ErrAlreadyExists) {
		t.Fatalf("expected ErrAlreadyExists, got %v", err)
	}
	count, err := st.CountUsers(ctx)
	if err != nil || count != 1 {
		t.Fatalf("count=%d err=%v", count, err)
	}
	users, err := st.ListUsers(ctx)
	if err != nil || len(users) != 1 {
		t.Fatalf("list=%d err=%v", len(users), err)
	}
	if _, err := st.GetUserByID(ctx, "missing"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestSessions(t *testing.T) {
	st := openTestStore(t)
	ctx := context.Background()
	u := testUser(t, st, "user@example.com")
	now := time.Now().UTC().Truncate(time.Microsecond)
	sess := store.Session{
		TokenHash:  "hash-" + id.New(),
		UserID:     u.ID,
		ExpiresAt:  now.Add(time.Hour),
		CreatedAt:  now,
		LastSeenAt: now,
	}
	if err := st.CreateSession(ctx, sess); err != nil {
		t.Fatalf("create session: %v", err)
	}
	got, err := st.GetSession(ctx, sess.TokenHash)
	if err != nil || got.UserID != u.ID || got.RevokedAt != nil {
		t.Fatalf("get session: %+v, %v", got, err)
	}
	seen := now.Add(time.Minute)
	if err := st.TouchSession(ctx, sess.TokenHash, seen); err != nil {
		t.Fatalf("touch session: %v", err)
	}
	got, err = st.GetSession(ctx, sess.TokenHash)
	if err != nil || !got.LastSeenAt.Equal(seen) {
		t.Fatalf("last_seen_at not updated: %+v, %v", got, err)
	}
	revokedAt := now.Add(2 * time.Minute)
	if err := st.RevokeSession(ctx, sess.TokenHash, revokedAt); err != nil {
		t.Fatalf("revoke session: %v", err)
	}
	got, err = st.GetSession(ctx, sess.TokenHash)
	if err != nil || got.RevokedAt == nil || !got.RevokedAt.Equal(revokedAt) {
		t.Fatalf("revoked_at not set: %+v, %v", got, err)
	}
	if err := st.RevokeSession(ctx, "unknown", revokedAt); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestAppsDeploymentsAndAudit(t *testing.T) {
	st := openTestStore(t)
	ctx := context.Background()
	u := testUser(t, st, "owner@example.com")
	now := time.Now().UTC().Truncate(time.Microsecond)

	app := store.App{
		ID: id.New(), OwnerID: u.ID, Name: "bot", Image: "alpine:3.20",
		Env: map[string]string{"TOKEN": "x"}, CPUMillis: 250, MemoryMB: 128,
		RestartPolicy: "unless-stopped", DesiredState: "stopped",
		CreatedAt: now, UpdatedAt: now,
	}
	if err := st.CreateApp(ctx, app); err != nil {
		t.Fatalf("create app: %v", err)
	}
	app.DesiredState = "running"
	app.RuntimeID = "tigeros-bot"
	app.UpdatedAt = now.Add(time.Minute)
	if err := st.UpdateApp(ctx, app); err != nil {
		t.Fatalf("update app: %v", err)
	}
	got, err := st.GetApp(ctx, app.ID)
	if err != nil || got.DesiredState != "running" || got.RuntimeID != "tigeros-bot" || got.Env["TOKEN"] != "x" {
		t.Fatalf("get app: %+v, %v", got, err)
	}
	if apps, err := st.ListApps(ctx); err != nil || len(apps) != 1 {
		t.Fatalf("list apps: %d, %v", len(apps), err)
	}
	if apps, err := st.ListAppsByOwner(ctx, u.ID); err != nil || len(apps) != 1 {
		t.Fatalf("list apps by owner: %d, %v", len(apps), err)
	}

	if err := st.CreateDeployment(ctx, store.Deployment{
		ID: id.New(), AppID: app.ID, ActorID: u.ID, Action: "start", Status: "success", CreatedAt: now,
	}); err != nil {
		t.Fatalf("create deployment: %v", err)
	}
	deps, err := st.ListDeploymentsByApp(ctx, app.ID)
	if err != nil || len(deps) != 1 || deps[0].Action != "start" {
		t.Fatalf("list deployments: %+v, %v", deps, err)
	}

	actor := u.ID
	if err := st.CreateAuditEvent(ctx, store.AuditEvent{
		ID: id.New(), ActorID: &actor, Action: "app.start", TargetType: "app",
		TargetID: app.ID, Metadata: map[string]string{"name": "bot"}, CreatedAt: now,
	}); err != nil {
		t.Fatalf("create audit: %v", err)
	}
	if err := st.CreateAuditEvent(ctx, store.AuditEvent{
		ID: id.New(), Action: "auth.failed", TargetType: "auth", CreatedAt: now.Add(time.Second),
	}); err != nil {
		t.Fatalf("create audit without actor: %v", err)
	}
	audit, err := st.ListAuditEvents(ctx, 10)
	if err != nil || len(audit) != 2 {
		t.Fatalf("list audit: %+v, %v", audit, err)
	}
	if audit[0].Action != "auth.failed" || audit[0].ActorID != nil {
		t.Fatalf("unexpected first audit event: %+v", audit[0])
	}
	if audit[1].ActorID == nil || *audit[1].ActorID != u.ID || audit[1].Metadata["name"] != "bot" {
		t.Fatalf("unexpected second audit event: %+v", audit[1])
	}

	if err := st.DeleteApp(ctx, app.ID); err != nil {
		t.Fatalf("delete app: %v", err)
	}
	if err := st.DeleteApp(ctx, app.ID); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("expected ErrNotFound on repeat delete, got %v", err)
	}
}

func TestForeignKeysEnforced(t *testing.T) {
	st := openTestStore(t)
	ctx := context.Background()
	app := store.App{
		ID: id.New(), OwnerID: "nonexistent", Name: "bad", Image: "alpine",
		CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
	}
	if err := st.CreateApp(ctx, app); err == nil {
		t.Fatal("expected foreign key violation for unknown owner")
	}
}
