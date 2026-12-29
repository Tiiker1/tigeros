package store

import (
	"context"
	"errors"

	"tigeros/internal/app"
)

var ErrNotFound = errors.New("not found")

type Store interface {
	ListApps(ctx context.Context) ([]app.App, error)
	GetApp(ctx context.Context, id string) (app.App, error)
	CreateApp(ctx context.Context, a app.App) (app.App, error)
	SetAppStatus(ctx context.Context, id string, status app.Status) (app.App, error)
	DeleteApp(ctx context.Context, id string) error
	Close() error
}
