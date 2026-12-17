package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/Tiiker1/tigeros/internal/id"
	"github.com/Tiiker1/tigeros/internal/models"
)

// Users stores user accounts.
type Users struct {
	db *sql.DB
}

// NewUsers creates a user repository.
func NewUsers(db *sql.DB) *Users {
	return &Users{db: db}
}

// Create inserts a user. An empty ID is generated automatically.
func (r *Users) Create(ctx context.Context, user *models.User) error {
	if user.ID == "" {
		generated, err := id.New()
		if err != nil {
			return err
		}
		user.ID = generated
	}
	if err := requireID(user.ID, "id"); err != nil {
		return err
	}
	if err := normalizeText(&user.Email, "email", 320); err != nil {
		return err
	}
	if !strings.Contains(user.Email, "@") {
		return fmt.Errorf("email must contain @")
	}
	if err := normalizeText(&user.DisplayName, "display_name", 120); err != nil {
		return err
	}
	if user.PasswordHash == "" {
		return fmt.Errorf("password_hash must not be empty")
	}
	if user.Role == "" {
		user.Role = "user"
	}
	if !oneOf(user.Role, "owner", "admin", "user") {
		return fmt.Errorf("role is not allowed")
	}

	err := r.db.QueryRowContext(ctx, `
		INSERT INTO users (id, email, display_name, password_hash, role)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, email, display_name, password_hash, role, created_at, updated_at
	`, user.ID, user.Email, user.DisplayName, user.PasswordHash, user.Role).Scan(
		&user.ID,
		&user.Email,
		&user.DisplayName,
		&user.PasswordHash,
		&user.Role,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("create user: %w", err)
	}
	return nil
}

// GetByID returns a user by ID.
func (r *Users) GetByID(ctx context.Context, userID string) (models.User, error) {
	return r.queryOne(ctx, `WHERE id = $1`, userID)
}

// GetByEmail returns a user by exact email address.
func (r *Users) GetByEmail(ctx context.Context, email string) (models.User, error) {
	return r.queryOne(ctx, `WHERE email = $1`, email)
}

// List returns all users ordered by creation time.
func (r *Users) List(ctx context.Context) ([]models.User, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, email, display_name, password_hash, role, created_at, updated_at
		FROM users
		ORDER BY created_at, id
	`)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()

	users := make([]models.User, 0)
	for rows.Next() {
		user, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate users: %w", err)
	}
	return users, nil
}

func (r *Users) queryOne(ctx context.Context, predicate, argument string) (models.User, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, email, display_name, password_hash, role, created_at, updated_at
		FROM users `+predicate, argument)

	user, err := scanUser(row)
	if err != nil {
		return models.User{}, fmt.Errorf("get user: %w", err)
	}
	return user, nil
}

func scanUser(row scanner) (models.User, error) {
	var user models.User
	if err := row.Scan(
		&user.ID,
		&user.Email,
		&user.DisplayName,
		&user.PasswordHash,
		&user.Role,
		&user.CreatedAt,
		&user.UpdatedAt,
	); err != nil {
		return models.User{}, err
	}
	return user, nil
}
