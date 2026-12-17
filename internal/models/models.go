// Package models defines platform resource records shared by repositories and services.
package models

import (
	"database/sql"
	"time"
)

// User is an account in the control plane.
type User struct {
	ID           string
	Email        string
	DisplayName  string
	PasswordHash string
	Role         string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// Application is a generic hosted workload record.
type Application struct {
	ID              string
	OwnerID         string
	Name            string
	Description     string
	ApplicationType string
	Runtime         string
	Status          string
	Config          []byte
	ResourceLimits  []byte
	EnvironmentRefs []byte
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// Node is a machine running the TigerOS node agent.
type Node struct {
	ID              string
	Name            string
	Address         string
	OperatingSystem string
	AgentVersion    string
	Status          string
	HeartbeatAt     sql.NullTime
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// Deployment records one requested application deployment or lifecycle operation.
type Deployment struct {
	ID            string
	ApplicationID string
	NodeID        sql.NullString
	Status        string
	Message       string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// AuditEvent records an administrative or system action.
type AuditEvent struct {
	ID         string
	ActorType  string
	ActorID    string
	Action     string
	TargetType string
	TargetID   string
	Metadata   []byte
	CreatedAt  time.Time
}
