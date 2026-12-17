package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/Tiiker1/tigeros/internal/id"
	"github.com/Tiiker1/tigeros/internal/models"
)

// Applications stores generic hosted application records.
type Applications struct {
	db *sql.DB
}

// NewApplications creates an application repository.
func NewApplications(db *sql.DB) *Applications {
	return &Applications{db: db}
}

// Create inserts an application. An empty ID is generated automatically.
func (r *Applications) Create(ctx context.Context, application *models.Application) error {
	if application.ID == "" {
		generated, err := id.New()
		if err != nil {
			return err
		}
		application.ID = generated
	}
	if err := requireID(application.ID, "id"); err != nil {
		return err
	}
	if err := requireID(application.OwnerID, "owner_id"); err != nil {
		return err
	}
	if err := normalizeText(&application.Name, "name", 120); err != nil {
		return err
	}
	if err := normalizeText(&application.ApplicationType, "application_type", 80); err != nil {
		return err
	}
	if err := normalizeText(&application.Runtime, "runtime", 80); err != nil {
		return err
	}
	if application.Status == "" {
		application.Status = "created"
	}
	if !applicationStatusAllowed(application.Status) {
		return fmt.Errorf("status is not allowed")
	}
	if err := validateJSONObject(application.Config, "config"); err != nil {
		return err
	}
	if err := validateJSONObject(application.ResourceLimits, "resource_limits"); err != nil {
		return err
	}
	if err := validateJSONArray(application.EnvironmentRefs, "environment_refs"); err != nil {
		return err
	}

	err := r.db.QueryRowContext(ctx, `
		INSERT INTO applications (
			id, owner_id, name, description, application_type, runtime, status,
			config, resource_limits, environment_refs
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id, owner_id, name, description, application_type, runtime, status,
			config, resource_limits, environment_refs, created_at, updated_at
	`,
		application.ID,
		application.OwnerID,
		application.Name,
		application.Description,
		application.ApplicationType,
		application.Runtime,
		application.Status,
		application.Config,
		application.ResourceLimits,
		application.EnvironmentRefs,
	).Scan(
		&application.ID,
		&application.OwnerID,
		&application.Name,
		&application.Description,
		&application.ApplicationType,
		&application.Runtime,
		&application.Status,
		&application.Config,
		&application.ResourceLimits,
		&application.EnvironmentRefs,
		&application.CreatedAt,
		&application.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("create application: %w", err)
	}
	return nil
}

// GetByID returns an application by ID.
func (r *Applications) GetByID(ctx context.Context, applicationID string) (models.Application, error) {
	row := r.db.QueryRowContext(ctx, applicationSelect+` WHERE id = $1`, applicationID)
	application, err := scanApplication(row)
	if err != nil {
		return models.Application{}, fmt.Errorf("get application: %w", err)
	}
	return application, nil
}

// ListByOwner returns applications owned by a user.
func (r *Applications) ListByOwner(ctx context.Context, ownerID string) ([]models.Application, error) {
	rows, err := r.db.QueryContext(ctx, applicationSelect+` WHERE owner_id = $1 ORDER BY created_at, id`, ownerID)
	if err != nil {
		return nil, fmt.Errorf("list applications by owner: %w", err)
	}
	defer rows.Close()

	applications := make([]models.Application, 0)
	for rows.Next() {
		application, err := scanApplication(rows)
		if err != nil {
			return nil, err
		}
		applications = append(applications, application)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate applications: %w", err)
	}
	return applications, nil
}

// UpdateStatus changes an application status and returns the updated record.
func (r *Applications) UpdateStatus(ctx context.Context, applicationID, status string) (models.Application, error) {
	if !applicationStatusAllowed(status) {
		return models.Application{}, fmt.Errorf("status is not allowed")
	}

	row := r.db.QueryRowContext(ctx, `
		UPDATE applications
		SET status = $2, updated_at = now()
		WHERE id = $1
		RETURNING id, owner_id, name, description, application_type, runtime, status,
			config, resource_limits, environment_refs, created_at, updated_at
	`, applicationID, status)

	application, err := scanApplication(row)
	if err != nil {
		return models.Application{}, fmt.Errorf("update application status: %w", err)
	}
	return application, nil
}

const applicationSelect = `
	SELECT id, owner_id, name, description, application_type, runtime, status,
		config, resource_limits, environment_refs, created_at, updated_at
	FROM applications
`

func scanApplication(row scanner) (models.Application, error) {
	var application models.Application
	if err := row.Scan(
		&application.ID,
		&application.OwnerID,
		&application.Name,
		&application.Description,
		&application.ApplicationType,
		&application.Runtime,
		&application.Status,
		&application.Config,
		&application.ResourceLimits,
		&application.EnvironmentRefs,
		&application.CreatedAt,
		&application.UpdatedAt,
	); err != nil {
		return models.Application{}, err
	}
	return application, nil
}

func applicationStatusAllowed(status string) bool {
	return oneOf(
		status,
		"created", "installing", "starting", "running", "stopping",
		"stopped", "restarting", "failed", "deleting",
	)
}
