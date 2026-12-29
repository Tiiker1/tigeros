package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/Tiiker1/tigeros/internal/store"
	"golang.org/x/crypto/bcrypt"
)

const (
	SessionCookieName = "tigeros_session"
	CSRFCookieName    = "tigeros_csrf"
	CSRFHeaderName    = "X-CSRF-Token"
	SessionTTL        = 24 * time.Hour
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidSession     = errors.New("invalid session")
	ErrCSRF               = errors.New("csrf check failed")
	ErrRateLimited        = errors.New("rate limited")
)

type Service struct {
	store         store.Store
	secureCookies bool
	now           func() time.Time
	limiter       *LoginLimiter
}

func NewService(st store.Store, secureCookies bool) *Service {
	return &Service{
		store:         st,
		secureCookies: secureCookies,
		now:           time.Now,
		limiter:       NewLoginLimiter(5, 15*time.Minute, 15*time.Minute),
	}
}

// For tests.
func (s *Service) SetNow(fn func() time.Time) { s.now = fn; s.limiter.now = fn }

func HashPassword(password string) (string, error) {
	if len(password) < 8 {
		return "", fmt.Errorf("password must be at least 8 characters")
	}
	b, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(b), nil
}

func CheckPassword(hash, password string) error {
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		return ErrInvalidCredentials
	}
	return nil
}

func GenerateToken() (raw string, hash string, err error) {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", "", fmt.Errorf("generate token: %w", err)
	}
	raw = base64.RawURLEncoding.EncodeToString(b[:])
	return raw, HashToken(raw), nil
}

func HashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func (s *Service) Authenticate(ctx context.Context, email, password, ip string) (store.User, string, string, error) {
	email = normalizeEmail(email)
	key := limiterKey(ip, email)
	if ok, retryAfter := s.limiter.Allow(key); !ok {
		return store.User{}, "", "", fmt.Errorf("%w: retry after %s", ErrRateLimited, retryAfter.Round(time.Second))
	}
	u, err := s.store.GetUserByEmail(ctx, email)
	if err != nil {
		s.limiter.Failure(key)
		if errors.Is(err, store.ErrNotFound) {
			return store.User{}, "", "", ErrInvalidCredentials
		}
		return store.User{}, "", "", err
	}
	if err := CheckPassword(u.PasswordHash, password); err != nil {
		s.limiter.Failure(key)
		return store.User{}, "", "", ErrInvalidCredentials
	}
	s.limiter.Success(key)
	raw, csrf, err := s.CreateSession(ctx, u.ID)
	if err != nil {
		return store.User{}, "", "", err
	}
	return u, raw, csrf, nil
}

func (s *Service) CreateSession(ctx context.Context, userID string) (rawToken string, csrfToken string, err error) {
	raw, hash, err := GenerateToken()
	if err != nil {
		return "", "", err
	}
	csrfRaw, _, err := GenerateToken()
	if err != nil {
		return "", "", err
	}
	// CSRF token is not secret-hashed in DB; it's a double-submit value.
	// We return it to the client to store in a readable cookie and echo in header.
	now := s.now()
	sess := store.Session{
		TokenHash:  hash,
		UserID:     userID,
		ExpiresAt:  now.Add(SessionTTL),
		CreatedAt:  now,
		LastSeenAt: now,
	}
	if err := s.store.CreateSession(ctx, sess); err != nil {
		return "", "", err
	}
	return raw, csrfRaw, nil
}

func (s *Service) ResolveSession(ctx context.Context, rawToken string) (store.User, store.Session, error) {
	if strings.TrimSpace(rawToken) == "" {
		return store.User{}, store.Session{}, ErrInvalidSession
	}
	sess, err := s.store.GetSession(ctx, HashToken(rawToken))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return store.User{}, store.Session{}, ErrInvalidSession
		}
		return store.User{}, store.Session{}, err
	}
	now := s.now()
	if sess.RevokedAt != nil || now.After(sess.ExpiresAt) {
		return store.User{}, store.Session{}, ErrInvalidSession
	}
	user, err := s.store.GetUserByID(ctx, sess.UserID)
	if err != nil {
		return store.User{}, store.Session{}, err
	}
	_ = s.store.TouchSession(ctx, sess.TokenHash, now)
	sess.LastSeenAt = now
	return user, sess, nil
}

func (s *Service) RevokeSession(ctx context.Context, rawToken string) error {
	if strings.TrimSpace(rawToken) == "" {
		return nil
	}
	err := s.store.RevokeSession(ctx, HashToken(rawToken), s.now())
	if errors.Is(err, store.ErrNotFound) {
		return nil
	}
	return err
}

func (s *Service) SetSessionCookies(w http.ResponseWriter, rawToken, csrfToken string) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    rawToken,
		Path:     "/",
		HttpOnly: true,
		Secure:   s.secureCookies,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(SessionTTL / time.Second),
	})
	http.SetCookie(w, &http.Cookie{
		Name:     CSRFCookieName,
		Value:    csrfToken,
		Path:     "/",
		HttpOnly: false,
		Secure:   s.secureCookies,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(SessionTTL / time.Second),
	})
}

func (s *Service) ClearSessionCookies(w http.ResponseWriter) {
	for _, c := range []struct {
		name     string
		httpOnly bool
	}{
		{SessionCookieName, true},
		{CSRFCookieName, false},
	} {
		http.SetCookie(w, &http.Cookie{
			Name:     c.name,
			Value:    "",
			Path:     "/",
			HttpOnly: c.httpOnly,
			Secure:   s.secureCookies,
			SameSite: http.SameSiteLaxMode,
			MaxAge:   -1,
			Expires:  time.Unix(0, 0),
		})
	}
}

func (s *Service) ValidateCSRF(r *http.Request) error {
	cookie, err := r.Cookie(CSRFCookieName)
	if err != nil || strings.TrimSpace(cookie.Value) == "" {
		return ErrCSRF
	}
	header := strings.TrimSpace(r.Header.Get(CSRFHeaderName))
	if header == "" {
		return ErrCSRF
	}
	if subtle.ConstantTimeCompare([]byte(cookie.Value), []byte(header)) != 1 {
		return ErrCSRF
	}
	return nil
}

func SessionTokenFromRequest(r *http.Request) string {
	c, err := r.Cookie(SessionCookieName)
	if err != nil {
		return ""
	}
	return c.Value
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func limiterKey(ip, email string) string {
	return strings.ToLower(strings.TrimSpace(ip)) + "|" + normalizeEmail(email)
}

// LoginLimiter is a simple in-memory rate limiter keyed by IP+email.
type LoginLimiter struct {
	mu          sync.Mutex
	failures    map[string]*limiterEntry
	maxFailures int
	window      time.Duration
	lockout     time.Duration
	now         func() time.Time
}

type limiterEntry struct {
	count       int
	firstFail   time.Time
	lockedUntil time.Time
}

func NewLoginLimiter(maxFailures int, window, lockout time.Duration) *LoginLimiter {
	return &LoginLimiter{
		failures:    map[string]*limiterEntry{},
		maxFailures: maxFailures,
		window:      window,
		lockout:     lockout,
		now:         time.Now,
	}
}

func (l *LoginLimiter) Allow(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	e, ok := l.failures[key]
	if !ok {
		return true, 0
	}
	now := l.now()
	if !e.lockedUntil.IsZero() {
		if now.Before(e.lockedUntil) {
			return false, e.lockedUntil.Sub(now)
		}
		// Lockout expired; reset state.
		delete(l.failures, key)
		return true, 0
	}
	if now.Sub(e.firstFail) > l.window {
		delete(l.failures, key)
		return true, 0
	}
	return true, 0
}

func (l *LoginLimiter) Failure(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	e, ok := l.failures[key]
	if !ok || (!e.lockedUntil.IsZero() && !now.Before(e.lockedUntil)) || now.Sub(e.firstFail) > l.window {
		e = &limiterEntry{count: 0, firstFail: now}
		l.failures[key] = e
	}
	e.count++
	if e.count >= l.maxFailures {
		e.lockedUntil = now.Add(l.lockout)
	}
}

func (l *LoginLimiter) Success(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.failures, key)
}
