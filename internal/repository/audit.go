package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/Tiiker1/tigeros/internal/id"
	"github.com/Tiiker1/tigeros/internal/models"
)

// Audit stores audit events.
type Audit struct {
	db *sql.DB
}

// NewAudit creates an audit repository.
func NewAudit(db *sql.DB) *Audit {
	return &Audit{db: db}
}

// Create inserts an audit event. An empty ID is generated automatically.
func (r *Audit) Create(ctx context.Context, event *models.AuditEvent) error {
	if event.ID == "" {
		generated, err := id.New()
		if err != nil {
			return err
		}
		event.ID = generated
	}
	if err := requireID(event.ID, "id"); err != nil {
		return err
	}
	if err := normalizeText(&event.ActorType, "actor_type", 40); err != nil {
		return err
	}
	if err := normalizeText(&event.ActorID, "actor_id", 120); err != nil {
		return err
	}
	if err := normalizeText(&event.Action, "action", 120); err != nil {
		return err
	}
	if err := normalizeText(&event.TargetType, "target_type", 40); err != nil {
		return err
	}
	if err := normalizeText(&event.TargetID, "target_id", 120); err != nil {
		return err
	}
	if len(event.Metadata) == 0 {
		event.Metadata = []byte(`{}`)
	}
	if err := validateJSONObject(event.Metadata, "metadata"); err != nil {
		return err
	}

	err := r.db.QueryRowContext(ctx, `
		INSERT INTO audit_events (id, actor_type, actor_id, action, target_type, target_id, metadata)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, actor_type, actor_id, action, target_type, target_id, metadata, created_at
	`, event.ID, event.ActorType, event.ActorID, event.Action, event.TargetType, event.TargetID, event.Metadata).Scan(
		&event.ID,
		&event.ActorType,
		&event.ActorID,
		&event.Action,
		&event.TargetType,
		&event.TargetID,
		&event.Metadata,
		&event.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("create audit event: %w", err)
	}
	return nil
}

// List returns the most recent audit events.
func (r *Audit) List(ctx context.Context, limit int) ([]models.AuditEvent, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT id, actor_type, actor_id, action, target_type, target_id, metadata, created_at
		FROM audit_events
		ORDER BY created_at DESC, id
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, fmt.Errorf("list audit events: %w", err)
	}
	defer rows.Close()

	events := make([]models.AuditEvent, 0)
	for rows.Next() {
		var event models.AuditEvent
		if err := rows.Scan(
			&event.ID,
			&event.ActorType,
			&event.ActorID,
			&event.Action,
			&event.TargetType,
			&event.TargetID,
			&event.Metadata,
			&event.CreatedAt,
		); err != nil {
			return nil, err
		}
		events = append(events, event)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate audit events: %w", err)
	}
	return events, nil
}
