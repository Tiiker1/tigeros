package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/Tiiker1/tigeros/internal/id"
	"github.com/Tiiker1/tigeros/internal/models"
)

// Deployments stores application deployment records.
type Deployments struct {
	db *sql.DB
}

// NewDeployments creates a deployment repository.
func NewDeployments(db *sql.DB) *Deployments {
	return &Deployments{db: db}
}

// Create inserts a deployment. An empty ID is generated automatically.
func (r *Deployments) Create(ctx context.Context, deployment *models.Deployment) error {
	if deployment.ID == "" {
		generated, err := id.New()
		if err != nil {
			return err
		}
		deployment.ID = generated
	}
	if err := requireID(deployment.ID, "id"); err != nil {
		return err
	}
	if err := requireID(deployment.ApplicationID, "application_id"); err != nil {
		return err
	}
	if deployment.NodeID.Valid {
		if err := requireID(deployment.NodeID.String, "node_id"); err != nil {
			return err
		}
	}
	if deployment.Status == "" {
		deployment.Status = "pending"
	}
	if !deploymentStatusAllowed(deployment.Status) {
		return fmt.Errorf("status is not allowed")
	}

	err := r.db.QueryRowContext(ctx, `
		INSERT INTO deployments (id, application_id, node_id, status, message)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, application_id, node_id, status, message, created_at, updated_at
	`, deployment.ID, deployment.ApplicationID, deployment.NodeID, deployment.Status, deployment.Message).Scan(
		&deployment.ID,
		&deployment.ApplicationID,
		&deployment.NodeID,
		&deployment.Status,
		&deployment.Message,
		&deployment.CreatedAt,
		&deployment.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("create deployment: %w", err)
	}
	return nil
}

// GetByID returns a deployment by ID.
func (r *Deployments) GetByID(ctx context.Context, deploymentID string) (models.Deployment, error) {
	row := r.db.QueryRowContext(ctx, deploymentSelect+` WHERE id = $1`, deploymentID)
	deployment, err := scanDeployment(row)
	if err != nil {
		return models.Deployment{}, fmt.Errorf("get deployment: %w", err)
	}
	return deployment, nil
}

// ListByApplication returns deployments for an application, newest first.
func (r *Deployments) ListByApplication(ctx context.Context, applicationID string) ([]models.Deployment, error) {
	rows, err := r.db.QueryContext(ctx,
		deploymentSelect+` WHERE application_id = $1 ORDER BY created_at DESC, id`,
		applicationID,
	)
	if err != nil {
		return nil, fmt.Errorf("list deployments by application: %w", err)
	}
	defer rows.Close()

	deployments := make([]models.Deployment, 0)
	for rows.Next() {
		deployment, err := scanDeployment(rows)
		if err != nil {
			return nil, err
		}
		deployments = append(deployments, deployment)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate deployments: %w", err)
	}
	return deployments, nil
}

// UpdateStatus changes a deployment status and returns the updated record.
func (r *Deployments) UpdateStatus(ctx context.Context, deploymentID, status, message string) (models.Deployment, error) {
	if !deploymentStatusAllowed(status) {
		return models.Deployment{}, fmt.Errorf("status is not allowed")
	}

	row := r.db.QueryRowContext(ctx, `
		UPDATE deployments
		SET status = $2, message = $3, updated_at = now()
		WHERE id = $1
		RETURNING id, application_id, node_id, status, message, created_at, updated_at
	`, deploymentID, status, message)

	deployment, err := scanDeployment(row)
	if err != nil {
		return models.Deployment{}, fmt.Errorf("update deployment status: %w", err)
	}
	return deployment, nil
}

const deploymentSelect = `
	SELECT id, application_id, node_id, status, message, created_at, updated_at
	FROM deployments
`

func scanDeployment(row scanner) (models.Deployment, error) {
	var deployment models.Deployment
	if err := row.Scan(
		&deployment.ID,
		&deployment.ApplicationID,
		&deployment.NodeID,
		&deployment.Status,
		&deployment.Message,
		&deployment.CreatedAt,
		&deployment.UpdatedAt,
	); err != nil {
		return models.Deployment{}, err
	}
	return deployment, nil
}

func deploymentStatusAllowed(status string) bool {
	return oneOf(status, "pending", "running", "completed", "failed", "cancelled")
}
