package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/Tiiker1/tigeros/internal/id"
	"github.com/Tiiker1/tigeros/internal/models"
)

// Nodes stores node agent records.
type Nodes struct {
	db *sql.DB
}

// NewNodes creates a node repository.
func NewNodes(db *sql.DB) *Nodes {
	return &Nodes{db: db}
}

// Create inserts a node. An empty ID is generated automatically.
func (r *Nodes) Create(ctx context.Context, node *models.Node) error {
	if node.ID == "" {
		generated, err := id.New()
		if err != nil {
			return err
		}
		node.ID = generated
	}
	if err := requireID(node.ID, "id"); err != nil {
		return err
	}
	if err := normalizeText(&node.Name, "name", 120); err != nil {
		return err
	}
	if err := normalizeText(&node.Address, "address", 255); err != nil {
		return err
	}
	if err := normalizeText(&node.OperatingSystem, "operating_system", 120); err != nil {
		return err
	}
	if node.Status == "" {
		node.Status = "unknown"
	}
	if !nodeStatusAllowed(node.Status) {
		return fmt.Errorf("status is not allowed")
	}

	err := r.db.QueryRowContext(ctx, `
		INSERT INTO nodes (id, name, address, operating_system, agent_version, status, heartbeat_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, name, address, operating_system, agent_version, status, heartbeat_at,
			created_at, updated_at
	`,
		node.ID,
		node.Name,
		node.Address,
		node.OperatingSystem,
		node.AgentVersion,
		node.Status,
		node.HeartbeatAt,
	).Scan(
		&node.ID,
		&node.Name,
		&node.Address,
		&node.OperatingSystem,
		&node.AgentVersion,
		&node.Status,
		&node.HeartbeatAt,
		&node.CreatedAt,
		&node.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("create node: %w", err)
	}
	return nil
}

// GetByID returns a node by ID.
func (r *Nodes) GetByID(ctx context.Context, nodeID string) (models.Node, error) {
	row := r.db.QueryRowContext(ctx, nodeSelect+` WHERE id = $1`, nodeID)
	node, err := scanNode(row)
	if err != nil {
		return models.Node{}, fmt.Errorf("get node: %w", err)
	}
	return node, nil
}

// List returns all nodes.
func (r *Nodes) List(ctx context.Context) ([]models.Node, error) {
	rows, err := r.db.QueryContext(ctx, nodeSelect+` ORDER BY created_at, id`)
	if err != nil {
		return nil, fmt.Errorf("list nodes: %w", err)
	}
	defer rows.Close()

	nodes := make([]models.Node, 0)
	for rows.Next() {
		node, err := scanNode(rows)
		if err != nil {
			return nil, err
		}
		nodes = append(nodes, node)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate nodes: %w", err)
	}
	return nodes, nil
}

// RecordHeartbeat marks a node online and updates its heartbeat timestamp.
func (r *Nodes) RecordHeartbeat(ctx context.Context, nodeID string) (models.Node, error) {
	row := r.db.QueryRowContext(ctx, `
		UPDATE nodes
		SET status = 'online', heartbeat_at = now(), updated_at = now()
		WHERE id = $1
		RETURNING id, name, address, operating_system, agent_version, status, heartbeat_at,
			created_at, updated_at
	`, nodeID)

	node, err := scanNode(row)
	if err != nil {
		return models.Node{}, fmt.Errorf("record node heartbeat: %w", err)
	}
	return node, nil
}

const nodeSelect = `
	SELECT id, name, address, operating_system, agent_version, status, heartbeat_at,
		created_at, updated_at
	FROM nodes
`

func scanNode(row scanner) (models.Node, error) {
	var node models.Node
	if err := row.Scan(
		&node.ID,
		&node.Name,
		&node.Address,
		&node.OperatingSystem,
		&node.AgentVersion,
		&node.Status,
		&node.HeartbeatAt,
		&node.CreatedAt,
		&node.UpdatedAt,
	); err != nil {
		return models.Node{}, err
	}
	return node, nil
}

func nodeStatusAllowed(status string) bool {
	return oneOf(status, "unknown", "online", "offline")
}
