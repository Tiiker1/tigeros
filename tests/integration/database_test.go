package integration

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"testing"

	"github.com/Tiiker1/tigeros/internal/database"
	"github.com/Tiiker1/tigeros/internal/models"
	"github.com/Tiiker1/tigeros/internal/repository"
)

func openTestDatabase(t *testing.T) *sql.DB {
	t.Helper()

	dsn := os.Getenv("TIGEROS_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TIGEROS_TEST_DATABASE_URL is not set")
	}

	ctx := context.Background()
	db, err := database.Open(ctx, dsn)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}

	t.Cleanup(func() {
		_, err := db.Exec(`
			TRUNCATE audit_events, deployments, applications, nodes, users RESTART IDENTITY CASCADE
		`)
		if err != nil {
			t.Errorf("cleanup test database: %v", err)
		}
		if err := db.Close(); err != nil {
			t.Errorf("close test database: %v", err)
		}
	})

	if err := database.MigrateUp(ctx, db); err != nil {
		t.Fatalf("migrate test database: %v", err)
	}
	_, err = db.Exec(`
		TRUNCATE audit_events, deployments, applications, nodes, users RESTART IDENTITY CASCADE
	`)
	if err != nil {
		t.Fatalf("truncate test database: %v", err)
	}

	return db
}

func TestDatabaseAndRepositories(t *testing.T) {
	ctx := context.Background()
	db := openTestDatabase(t)

	version, err := database.CurrentVersion(ctx, db)
	if err != nil {
		t.Fatalf("CurrentVersion() returned an error: %v", err)
	}
	if version != 1 {
		t.Fatalf("migration version = %d, want 1", version)
	}

	users := repository.NewUsers(db)
	applications := repository.NewApplications(db)
	nodes := repository.NewNodes(db)
	deployments := repository.NewDeployments(db)
	audit := repository.NewAudit(db)

	user := models.User{
		Email:        "owner@example.test",
		DisplayName:  "Integration Owner",
		PasswordHash: "test-hash-not-a-real-secret",
		Role:         "owner",
	}
	if err := users.Create(ctx, &user); err != nil {
		t.Fatalf("create user: %v", err)
	}
	if user.ID == "" {
		t.Fatal("create user did not assign an ID")
	}
	if user.CreatedAt.IsZero() {
		t.Fatal("create user did not set created_at")
	}

	fetchedUser, err := users.GetByEmail(ctx, user.Email)
	if err != nil {
		t.Fatalf("get user by email: %v", err)
	}
	if fetchedUser.ID != user.ID {
		t.Fatalf("fetched user ID = %q, want %q", fetchedUser.ID, user.ID)
	}

	allUsers, err := users.List(ctx)
	if err != nil {
		t.Fatalf("list users: %v", err)
	}
	if len(allUsers) != 1 {
		t.Fatalf("len(users) = %d, want 1", len(allUsers))
	}

	application := models.Application{
		OwnerID:         user.ID,
		Name:            "test-bot",
		Description:     "Integration test application",
		ApplicationType: "discord_bot",
		Runtime:         "oci",
		Config:          []byte(`{"template":"python-discord"}`),
		ResourceLimits:  []byte(`{"cpu":"0.5","memory_mb":512}`),
		EnvironmentRefs: []byte(`[]`),
	}
	if err := applications.Create(ctx, &application); err != nil {
		t.Fatalf("create application: %v", err)
	}
	if application.Status != "created" {
		t.Fatalf("application status = %q, want created", application.Status)
	}

	updatedApplication, err := applications.UpdateStatus(ctx, application.ID, "running")
	if err != nil {
		t.Fatalf("update application status: %v", err)
	}
	if updatedApplication.Status != "running" {
		t.Fatalf("updated status = %q, want running", updatedApplication.Status)
	}

	ownerApplications, err := applications.ListByOwner(ctx, user.ID)
	if err != nil {
		t.Fatalf("list applications by owner: %v", err)
	}
	if len(ownerApplications) != 1 {
		t.Fatalf("len(applications) = %d, want 1", len(ownerApplications))
	}

	node := models.Node{
		Name:            "node-1",
		Address:         "127.0.0.1",
		OperatingSystem: "Debian 13",
		AgentVersion:    "0.4.0-dev",
	}
	if err := nodes.Create(ctx, &node); err != nil {
		t.Fatalf("create node: %v", err)
	}
	if node.Status != "unknown" {
		t.Fatalf("node status = %q, want unknown", node.Status)
	}

	heartbeatNode, err := nodes.RecordHeartbeat(ctx, node.ID)
	if err != nil {
		t.Fatalf("record heartbeat: %v", err)
	}
	if heartbeatNode.Status != "online" || !heartbeatNode.HeartbeatAt.Valid {
		t.Fatalf("heartbeat node = %+v, want online with timestamp", heartbeatNode)
	}

	allNodes, err := nodes.List(ctx)
	if err != nil {
		t.Fatalf("list nodes: %v", err)
	}
	if len(allNodes) != 1 {
		t.Fatalf("len(nodes) = %d, want 1", len(allNodes))
	}

	deployment := models.Deployment{
		ApplicationID: application.ID,
		NodeID:        sql.NullString{String: node.ID, Valid: true},
		Message:       "queued",
	}
	if err := deployments.Create(ctx, &deployment); err != nil {
		t.Fatalf("create deployment: %v", err)
	}
	if deployment.Status != "pending" {
		t.Fatalf("deployment status = %q, want pending", deployment.Status)
	}

	completedDeployment, err := deployments.UpdateStatus(ctx, deployment.ID, "completed", "deployed")
	if err != nil {
		t.Fatalf("update deployment status: %v", err)
	}
	if completedDeployment.Status != "completed" {
		t.Fatalf("deployment status = %q, want completed", completedDeployment.Status)
	}

	applicationDeployments, err := deployments.ListByApplication(ctx, application.ID)
	if err != nil {
		t.Fatalf("list deployments by application: %v", err)
	}
	if len(applicationDeployments) != 1 {
		t.Fatalf("len(deployments) = %d, want 1", len(applicationDeployments))
	}

	event := models.AuditEvent{
		ActorType:  "user",
		ActorID:    user.ID,
		Action:     "application.created",
		TargetType: "application",
		TargetID:   application.ID,
		Metadata:   []byte(`{"source":"integration"}`),
	}
	if err := audit.Create(ctx, &event); err != nil {
		t.Fatalf("create audit event: %v", err)
	}

	events, err := audit.List(ctx, 10)
	if err != nil {
		t.Fatalf("list audit events: %v", err)
	}
	if len(events) != 1 || events[0].Action != "application.created" {
		t.Fatalf("audit events = %+v", events)
	}

	if _, err := users.GetByID(ctx, "00000000-0000-4000-8000-000000000000"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("GetByID() error = %v, want sql.ErrNoRows", err)
	}

	if err := database.MigrateDown(ctx, db, 0); err != nil {
		t.Fatalf("migrate down: %v", err)
	}
	version, err = database.CurrentVersion(ctx, db)
	if err != nil {
		t.Fatalf("CurrentVersion() after rollback: %v", err)
	}
	if version != 0 {
		t.Fatalf("version after rollback = %d, want 0", version)
	}
	if err := database.MigrateUp(ctx, db); err != nil {
		t.Fatalf("migrate up after rollback: %v", err)
	}
}
