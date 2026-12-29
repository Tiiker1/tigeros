package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Tiiker1/tigeros/internal/auth"
	"github.com/Tiiker1/tigeros/internal/runtime/mock"
	"github.com/Tiiker1/tigeros/internal/store"
	"github.com/Tiiker1/tigeros/internal/store/memory"
)

func newTestAPI(t *testing.T) (*API, *memory.Store, *mock.Runtime) {
	t.Helper()
	st := memory.New()
	rt := mock.New()
	svc := auth.NewService(st, false)
	a := New(Config{Store: st, Auth: svc, Runtime: rt})
	return a, st, rt
}

func doJSON(t *testing.T, h http.Handler, method, path string, body any, cookies []*http.Cookie, csrf string) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("encode body: %v", err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for _, c := range cookies {
		req.AddCookie(c)
	}
	if csrf != "" {
		req.Header.Set(auth.CSRFHeaderName, csrf)
	}
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	return rr
}

func setupAdmin(t *testing.T, h http.Handler) ([]*http.Cookie, string) {
	t.Helper()
	rr := doJSON(t, h, http.MethodPost, "/api/v1/auth/setup", map[string]string{"email": "admin@example.com", "password": "password123"}, nil, "")
	if rr.Code != http.StatusCreated {
		t.Fatalf("setup status=%d body=%s", rr.Code, rr.Body.String())
	}
	var resp authResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	return rr.Result().Cookies(), resp.CSRFToken
}

func login(t *testing.T, h http.Handler, email, password string) ([]*http.Cookie, string) {
	t.Helper()
	rr := doJSON(t, h, http.MethodPost, "/api/v1/auth/login", map[string]string{"email": email, "password": password}, nil, "")
	if rr.Code != http.StatusOK {
		t.Fatalf("login status=%d body=%s", rr.Code, rr.Body.String())
	}
	var resp authResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	return rr.Result().Cookies(), resp.CSRFToken
}

func TestHealthVersionAndSetupLogin(t *testing.T) {
	a, _, _ := newTestAPI(t)
	h := a.Router()

	rr := doJSON(t, h, http.MethodGet, "/healthz", nil, nil, "")
	if rr.Code != 200 || !bytes.Contains(rr.Body.Bytes(), []byte(`"ok"`)) {
		t.Fatalf("health: %d %s", rr.Code, rr.Body.String())
	}
	rr = doJSON(t, h, http.MethodGet, "/api/v1/version", nil, nil, "")
	if rr.Code != 200 || !bytes.Contains(rr.Body.Bytes(), []byte(`"0.1.0"`)) {
		t.Fatalf("version: %d %s", rr.Code, rr.Body.String())
	}

	cookies, csrf := setupAdmin(t, h)
	if csrf == "" || len(cookies) == 0 {
		t.Fatalf("expected cookies/csrf")
	}

	// second setup should fail
	rr = doJSON(t, h, http.MethodPost, "/api/v1/auth/setup", map[string]string{"email": "x@example.com", "password": "password123"}, nil, "")
	if rr.Code != http.StatusConflict {
		t.Fatalf("second setup status=%d body=%s", rr.Code, rr.Body.String())
	}

	// login works
	c2, csrf2 := login(t, h, "admin@example.com", "password123")
	if csrf2 == "" || len(c2) == 0 {
		t.Fatalf("expected login cookies")
	}
}

func TestAuthBypassAndCSRF(t *testing.T) {
	a, _, _ := newTestAPI(t)
	h := a.Router()
	setupAdmin(t, h)

	// no session
	rr := doJSON(t, h, http.MethodGet, "/api/v1/apps", nil, nil, "")
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rr.Code)
	}

	// login but missing CSRF on mutating endpoint
	cookies, _ := login(t, h, "admin@example.com", "password123")
	rr = doJSON(t, h, http.MethodPost, "/api/v1/apps", map[string]any{
		"name": "app1", "image": "nginx:latest", "cpu_millis": 100, "memory_mb": 64, "restart_policy": "unless-stopped",
	}, cookies, "")
	if rr.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for missing CSRF, got %d body=%s", rr.Code, rr.Body.String())
	}
}

func TestRBACAndOwnership(t *testing.T) {
	a, st, _ := newTestAPI(t)
	h := a.Router()
	adminCookies, adminCSRF := setupAdmin(t, h)

	// create normal user as admin
	rr := doJSON(t, h, http.MethodPost, "/api/v1/users", map[string]string{"email": "user@example.com", "password": "password123", "role": "user"}, adminCookies, adminCSRF)
	if rr.Code != http.StatusCreated {
		t.Fatalf("create user status=%d body=%s", rr.Code, rr.Body.String())
	}
	userCookies, userCSRF := login(t, h, "user@example.com", "password123")

	// admin creates app
	rr = doJSON(t, h, http.MethodPost, "/api/v1/apps", map[string]any{
		"name": "admin-app", "image": "nginx:latest", "env": map[string]string{"A": "B"}, "cpu_millis": 100, "memory_mb": 64, "restart_policy": "unless-stopped",
	}, adminCookies, adminCSRF)
	if rr.Code != http.StatusCreated {
		t.Fatalf("create app status=%d body=%s", rr.Code, rr.Body.String())
	}
	var adminApp store.App
	if err := json.Unmarshal(rr.Body.Bytes(), &adminApp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	// user cannot see admin's app
	rr = doJSON(t, h, http.MethodGet, "/api/v1/apps/"+adminApp.ID, nil, userCookies, "")
	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for other user's app, got %d body=%s", rr.Code, rr.Body.String())
	}

	// user creates own app
	rr = doJSON(t, h, http.MethodPost, "/api/v1/apps", map[string]any{
		"name": "user-app", "image": "redis:7", "cpu_millis": 100, "memory_mb": 64, "restart_policy": "unless-stopped",
	}, userCookies, userCSRF)
	if rr.Code != http.StatusCreated {
		t.Fatalf("create user app status=%d body=%s", rr.Code, rr.Body.String())
	}
	var userApp store.App
	_ = json.Unmarshal(rr.Body.Bytes(), &userApp)

	// user list should only include own app
	rr = doJSON(t, h, http.MethodGet, "/api/v1/apps", nil, userCookies, "")
	if rr.Code != 200 {
		t.Fatalf("list apps status=%d", rr.Code)
	}
	var appList struct {
		Items []store.App `json:"items"`
	}
	_ = json.Unmarshal(rr.Body.Bytes(), &appList)
	apps := appList.Items
	if len(apps) != 1 || apps[0].ID != userApp.ID {
		t.Fatalf("expected only own app, got %+v", apps)
	}

	// user cannot access admin endpoints
	rr = doJSON(t, h, http.MethodGet, "/api/v1/users", nil, userCookies, "")
	if rr.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", rr.Code)
	}
	rr = doJSON(t, h, http.MethodGet, "/api/v1/audit", nil, userCookies, "")
	if rr.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", rr.Code)
	}

	// admin can access
	rr = doJSON(t, h, http.MethodGet, "/api/v1/users", nil, adminCookies, "")
	if rr.Code != 200 {
		t.Fatalf("admin list users status=%d", rr.Code)
	}

	// sanity: store has both apps
	all, _ := st.ListApps(context.Background())
	if len(all) != 2 {
		t.Fatalf("expected 2 apps in store, got %d", len(all))
	}
}

func TestAppLifecycleAndAudit(t *testing.T) {
	a, st, _ := newTestAPI(t)
	h := a.Router()
	adminCookies, adminCSRF := setupAdmin(t, h)

	rr := doJSON(t, h, http.MethodPost, "/api/v1/apps", map[string]any{
		"name": "mybot", "image": "ghcr.io/example/bot:1.0.0", "env": map[string]string{"TOKEN": "x"}, "cpu_millis": 250, "memory_mb": 128, "restart_policy": "unless-stopped",
	}, adminCookies, adminCSRF)
	if rr.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", rr.Code, rr.Body.String())
	}
	var app store.App
	_ = json.Unmarshal(rr.Body.Bytes(), &app)

	// start
	rr = doJSON(t, h, http.MethodPost, "/api/v1/apps/"+app.ID+"/start", nil, adminCookies, adminCSRF)
	if rr.Code != 200 {
		t.Fatalf("start status=%d body=%s", rr.Code, rr.Body.String())
	}
	// logs
	rr = doJSON(t, h, http.MethodGet, "/api/v1/apps/"+app.ID+"/logs?lines=10", nil, adminCookies, "")
	if rr.Code != 200 || !bytes.Contains(rr.Body.Bytes(), []byte("lines")) {
		t.Fatalf("logs status=%d body=%s", rr.Code, rr.Body.String())
	}
	// delete
	rr = doJSON(t, h, http.MethodDelete, "/api/v1/apps/"+app.ID, nil, adminCookies, adminCSRF)
	if rr.Code != http.StatusNoContent {
		t.Fatalf("delete status=%d body=%s", rr.Code, rr.Body.String())
	}

	events, err := st.ListAuditEvents(context.Background(), 100)
	if err != nil {
		t.Fatalf("list audit: %v", err)
	}
	if len(events) == 0 {
		t.Fatalf("expected audit events")
	}
}

func TestInvalidImageRejected(t *testing.T) {
	a, _, _ := newTestAPI(t)
	h := a.Router()
	adminCookies, adminCSRF := setupAdmin(t, h)

	rr := doJSON(t, h, http.MethodPost, "/api/v1/apps", map[string]any{
		"name": "bad", "image": "nginx;rm -rf /", "cpu_millis": 100, "memory_mb": 64, "restart_policy": "unless-stopped",
	}, adminCookies, adminCSRF)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d body=%s", rr.Code, rr.Body.String())
	}
}

func TestReadyz(t *testing.T) {
	a, _, rt := newTestAPI(t)
	h := a.Router()
	rr := doJSON(t, h, http.MethodGet, "/readyz", nil, nil, "")
	if rr.Code != 200 {
		t.Fatalf("readyz status=%d body=%s", rr.Code, rr.Body.String())
	}
	rt.SetPingErr(context.DeadlineExceeded)
	rr = doJSON(t, h, http.MethodGet, "/readyz", nil, nil, "")
	if rr.Code != 503 {
		t.Fatalf("readyz should fail, got %d", rr.Code)
	}
}
