package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Tiiker1/tigeros/internal/id"
	"github.com/Tiiker1/tigeros/internal/store"
	"github.com/Tiiker1/tigeros/internal/store/memory"
)

func TestHashAndCheckPassword(t *testing.T) {
	hash, err := HashPassword("correct horse battery staple")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if err := CheckPassword(hash, "correct horse battery staple"); err != nil {
		t.Fatalf("CheckPassword: %v", err)
	}
	if err := CheckPassword(hash, "wrong"); err == nil {
		t.Fatalf("expected error for wrong password")
	}
}

func TestHashPasswordTooShort(t *testing.T) {
	if _, err := HashPassword("short"); err == nil {
		t.Fatalf("expected error")
	}
}

func TestGenerateTokenAndHash(t *testing.T) {
	raw, hash, err := GenerateToken()
	if err != nil {
		t.Fatalf("GenerateToken: %v", err)
	}
	if raw == "" || hash == "" {
		t.Fatalf("empty token/hash")
	}
	if HashToken(raw) != hash {
		t.Fatalf("hash mismatch")
	}
	raw2, hash2, err := GenerateToken()
	if err != nil {
		t.Fatalf("GenerateToken: %v", err)
	}
	if raw == raw2 || hash == hash2 {
		t.Fatalf("tokens should be random")
	}
}

func TestCSRFValidation(t *testing.T) {
	st := memory.New()
	svc := NewService(st, false)

	r := httptest.NewRequest("POST", "/x", nil)
	if err := svc.ValidateCSRF(r); err == nil {
		t.Fatalf("expected csrf error")
	}

	r2 := httptest.NewRequest("POST", "/x", nil)
	r2.Header.Set(CSRFHeaderName, "token")
	r2.AddCookie(&http.Cookie{Name: CSRFCookieName, Value: "token"})
	if err := svc.ValidateCSRF(r2); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	r3 := httptest.NewRequest("POST", "/x", nil)
	r3.Header.Set(CSRFHeaderName, "other")
	r3.AddCookie(&http.Cookie{Name: CSRFCookieName, Value: "token"})
	if err := svc.ValidateCSRF(r3); err == nil {
		t.Fatalf("expected mismatch error")
	}
}

func TestLoginRateLimiter(t *testing.T) {
	l := NewLoginLimiter(3, 15*time.Minute, 15*time.Minute)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	l.now = func() time.Time { return now }
	key := "127.0.0.1|admin@example.com"
	for i := 0; i < 3; i++ {
		if ok, _ := l.Allow(key); !ok {
			t.Fatalf("should allow before limit")
		}
		l.Failure(key)
	}
	if ok, retry := l.Allow(key); ok || retry <= 0 {
		t.Fatalf("expected lockout, ok=%v retry=%v", ok, retry)
	}
	// after lockout window
	l.now = func() time.Time { return now.Add(16 * time.Minute) }
	if ok, _ := l.Allow(key); !ok {
		t.Fatalf("should allow after lockout")
	}
}

func TestAuthenticateAndSession(t *testing.T) {
	ctx := context.Background()
	st := memory.New()
	svc := NewService(st, false)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	svc.SetNow(func() time.Time { return now })

	hash, err := HashPassword("password123")
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	u := store.User{ID: id.New(), Email: "admin@example.com", PasswordHash: hash, Role: store.RoleAdmin, CreatedAt: now}
	if err := st.CreateUser(ctx, u); err != nil {
		t.Fatalf("create user: %v", err)
	}

	got, raw, csrf, err := svc.Authenticate(ctx, "admin@example.com", "password123", "127.0.0.1")
	if err != nil {
		t.Fatalf("Authenticate: %v", err)
	}
	if got.ID != u.ID || raw == "" || csrf == "" {
		t.Fatalf("unexpected auth result")
	}

	resolved, sess, err := svc.ResolveSession(ctx, raw)
	if err != nil {
		t.Fatalf("ResolveSession: %v", err)
	}
	if resolved.ID != u.ID || sess.UserID != u.ID {
		t.Fatalf("wrong session")
	}

	if err := svc.RevokeSession(ctx, raw); err != nil {
		t.Fatalf("RevokeSession: %v", err)
	}
	if _, _, err := svc.ResolveSession(ctx, raw); err == nil {
		t.Fatalf("expected invalid session after revoke")
	}
}
