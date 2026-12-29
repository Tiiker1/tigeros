package store

import (
	"context"
	"sort"
	"sync"
	"time"

	"tigeros/internal/app"
)

type Memory struct {
	mu   sync.RWMutex
	apps map[string]app.App
}

func NewMemory() *Memory {
	return &Memory{apps: map[string]app.App{}}
}

func (m *Memory) ListApps(_ context.Context) ([]app.App, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]app.App, 0, len(m.apps))
	for _, a := range m.apps {
		out = append(out, a)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].ID < out[j].ID
		}
		return out[i].CreatedAt.Before(out[j].CreatedAt)
	})
	return out, nil
}

func (m *Memory) GetApp(_ context.Context, id string) (app.App, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	a, ok := m.apps[id]
	if !ok {
		return app.App{}, ErrNotFound
	}
	return a, nil
}

func (m *Memory) CreateApp(_ context.Context, a app.App) (app.App, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.apps[a.ID] = a
	return a, nil
}

func (m *Memory) SetAppStatus(_ context.Context, id string, status app.Status) (app.App, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	a, ok := m.apps[id]
	if !ok {
		return app.App{}, ErrNotFound
	}
	a.Status = status
	a.UpdatedAt = time.Now().UTC()
	m.apps[id] = a
	return a, nil
}

func (m *Memory) DeleteApp(_ context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.apps[id]; !ok {
		return ErrNotFound
	}
	delete(m.apps, id)
	return nil
}

func (m *Memory) Close() error { return nil }
