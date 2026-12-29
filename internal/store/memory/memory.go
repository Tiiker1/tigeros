package memory

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/Tiiker1/tigeros/internal/store"
)

type Store struct {
	mu          sync.RWMutex
	users       map[string]store.User
	usersByMail map[string]string
	sessions    map[string]store.Session
	apps        map[string]store.App
	deployments []store.Deployment
	audits      []store.AuditEvent
}

func New() *Store {
	return &Store{
		users:       map[string]store.User{},
		usersByMail: map[string]string{},
		sessions:    map[string]store.Session{},
		apps:        map[string]store.App{},
	}
}

func (s *Store) Migrate(context.Context) error { return nil }
func (s *Store) Close() error                  { return nil }
func (s *Store) Ping(context.Context) error    { return nil }

func (s *Store) CreateUser(_ context.Context, u store.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	email := strings.ToLower(strings.TrimSpace(u.Email))
	if _, ok := s.usersByMail[email]; ok {
		return store.ErrAlreadyExists
	}
	if _, ok := s.users[u.ID]; ok {
		return store.ErrAlreadyExists
	}
	u.Email = email
	s.users[u.ID] = u
	s.usersByMail[email] = u.ID
	return nil
}

func (s *Store) GetUserByEmail(_ context.Context, email string) (store.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	id, ok := s.usersByMail[strings.ToLower(strings.TrimSpace(email))]
	if !ok {
		return store.User{}, store.ErrNotFound
	}
	u, ok := s.users[id]
	if !ok {
		return store.User{}, store.ErrNotFound
	}
	return u, nil
}

func (s *Store) GetUserByID(_ context.Context, id string) (store.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.users[id]
	if !ok {
		return store.User{}, store.ErrNotFound
	}
	return u, nil
}

func (s *Store) ListUsers(_ context.Context) ([]store.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]store.User, 0, len(s.users))
	for _, u := range s.users {
		out = append(out, u)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out, nil
}

func (s *Store) CountUsers(_ context.Context) (int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.users), nil
}

func (s *Store) CreateSession(_ context.Context, sess store.Session) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.sessions[sess.TokenHash]; ok {
		return store.ErrAlreadyExists
	}
	s.sessions[sess.TokenHash] = sess
	return nil
}

func (s *Store) GetSession(_ context.Context, tokenHash string) (store.Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sess, ok := s.sessions[tokenHash]
	if !ok {
		return store.Session{}, store.ErrNotFound
	}
	return sess, nil
}

func (s *Store) RevokeSession(_ context.Context, tokenHash string, at time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, ok := s.sessions[tokenHash]
	if !ok {
		return store.ErrNotFound
	}
	if sess.RevokedAt == nil {
		sess.RevokedAt = &at
		s.sessions[tokenHash] = sess
	}
	return nil
}

func (s *Store) TouchSession(_ context.Context, tokenHash string, at time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, ok := s.sessions[tokenHash]
	if !ok {
		return store.ErrNotFound
	}
	sess.LastSeenAt = at
	s.sessions[tokenHash] = sess
	return nil
}

func (s *Store) CreateApp(_ context.Context, a store.App) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.apps[a.ID]; ok {
		return store.ErrAlreadyExists
	}
	a.Env = cloneMap(a.Env)
	s.apps[a.ID] = a
	return nil
}

func (s *Store) UpdateApp(_ context.Context, a store.App) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.apps[a.ID]; !ok {
		return store.ErrNotFound
	}
	a.Env = cloneMap(a.Env)
	s.apps[a.ID] = a
	return nil
}

func (s *Store) DeleteApp(_ context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.apps[id]; !ok {
		return store.ErrNotFound
	}
	delete(s.apps, id)
	return nil
}

func (s *Store) GetApp(_ context.Context, id string) (store.App, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	a, ok := s.apps[id]
	if !ok {
		return store.App{}, store.ErrNotFound
	}
	a.Env = cloneMap(a.Env)
	return a, nil
}

func (s *Store) ListApps(_ context.Context) ([]store.App, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]store.App, 0, len(s.apps))
	for _, a := range s.apps {
		a.Env = cloneMap(a.Env)
		out = append(out, a)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}

func (s *Store) ListAppsByOwner(_ context.Context, ownerID string) ([]store.App, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []store.App{}
	for _, a := range s.apps {
		if a.OwnerID == ownerID {
			a.Env = cloneMap(a.Env)
			out = append(out, a)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}

func (s *Store) CreateDeployment(_ context.Context, d store.Deployment) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.deployments = append(s.deployments, d)
	return nil
}

func (s *Store) ListDeploymentsByApp(_ context.Context, appID string) ([]store.Deployment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []store.Deployment{}
	for _, d := range s.deployments {
		if d.AppID == appID {
			out = append(out, d)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}

func (s *Store) CreateAuditEvent(_ context.Context, e store.AuditEvent) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	e.Metadata = cloneMap(e.Metadata)
	s.audits = append(s.audits, e)
	return nil
}

func (s *Store) ListAuditEvents(_ context.Context, limit int) ([]store.AuditEvent, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	out := make([]store.AuditEvent, len(s.audits))
	copy(out, s.audits)
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	if len(out) > limit {
		out = out[:limit]
	}
	for i := range out {
		out[i].Metadata = cloneMap(out[i].Metadata)
	}
	return out, nil
}

func cloneMap(in map[string]string) map[string]string {
	if in == nil {
		return map[string]string{}
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}
