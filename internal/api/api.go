package api

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/Tiiker1/tigeros/internal/auth"
	"github.com/Tiiker1/tigeros/internal/id"
	"github.com/Tiiker1/tigeros/internal/runtime"
	"github.com/Tiiker1/tigeros/internal/store"
	"github.com/Tiiker1/tigeros/internal/version"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Config struct {
	Store   store.Store
	Auth    *auth.Service
	Runtime runtime.Runtime
	WebDir  string
	Logger  *slog.Logger
}

type API struct {
	store   store.Store
	auth    *auth.Service
	runtime runtime.Runtime
	webDir  string
	log     *slog.Logger
}

func New(cfg Config) *API {
	log := cfg.Logger
	if log == nil {
		log = slog.Default()
	}
	return &API{store: cfg.Store, auth: cfg.Auth, runtime: cfg.Runtime, webDir: cfg.WebDir, log: log}
}

func (a *API) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(a.recoverer)
	r.Use(a.loggerMiddleware)

	r.Get("/healthz", a.handleHealthz)
	r.Get("/readyz", a.handleReadyz)

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/version", a.handleVersion)
		r.Post("/auth/setup", a.handleSetup)
		r.Post("/auth/login", a.handleLogin)

		r.Group(func(r chi.Router) {
			r.Use(a.requireAuth)
			r.Post("/auth/logout", a.handleLogout)
			r.Get("/auth/me", a.handleMe)

			r.Get("/apps", a.handleListApps)
			r.Post("/apps", a.handleCreateApp)
			r.Get("/apps/{id}", a.handleGetApp)
			r.Post("/apps/{id}/start", a.handleStartApp)
			r.Post("/apps/{id}/stop", a.handleStopApp)
			r.Post("/apps/{id}/restart", a.handleRestartApp)
			r.Delete("/apps/{id}", a.handleDeleteApp)
			r.Get("/apps/{id}/logs", a.handleAppLogs)

			r.With(a.requireAdmin).Get("/audit", a.handleListAudit)
			r.With(a.requireAdmin).Get("/users", a.handleListUsers)
			r.With(a.requireAdmin).Post("/users", a.handleCreateUser)
		})
	})

	r.NotFound(a.serveWeb)

	return r
}

// serveWeb serves the built dashboard from WebDir with an SPA fallback.
// It rejects path traversal, symlink escapes, and unknown /api/ routes.
func (a *API) serveWeb(w http.ResponseWriter, r *http.Request) {
	if a.webDir == "" || strings.HasPrefix(r.URL.Path, "/api/") {
		writeError(w, http.StatusNotFound, "not_found", "not found")
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
		return
	}
	for k, v := range map[string]string{
		"X-Content-Type-Options": "nosniff",
		"X-Frame-Options":        "DENY",
		"Referrer-Policy":        "no-referrer",
	} {
		w.Header().Set(k, v)
	}

	root, err := filepath.Abs(a.webDir)
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "not found")
		return
	}
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "not found")
		return
	}

	clean := filepath.Clean("/" + r.URL.Path)
	target := filepath.Join(root, filepath.FromSlash(strings.TrimPrefix(clean, "/")))
	realTarget, err := filepath.EvalSymlinks(target)
	if err != nil {
		// Missing file: fall through to SPA index.html below.
		realTarget = ""
	}
	if realTarget != "" {
		rel, relErr := filepath.Rel(realRoot, realTarget)
		if relErr != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			writeError(w, http.StatusNotFound, "not_found", "not found")
			return
		}
		if info, statErr := os.Stat(realTarget); statErr == nil && info.Mode().IsRegular() {
			http.ServeFile(w, r, realTarget)
			return
		}
	}

	index := filepath.Join(realRoot, "index.html")
	if info, statErr := os.Stat(index); statErr != nil || !info.Mode().IsRegular() {
		writeError(w, http.StatusNotFound, "not_found", "dashboard assets not installed")
		return
	}
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeFile(w, r, index)
}

type errorResponse struct {
	Error errorBody `json:"error"`
}
type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorResponse{Error: errorBody{Code: code, Message: message}})
}

func (a *API) recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				a.log.Error("panic", "panic", rec, "request_id", middleware.GetReqID(r.Context()))
				writeError(w, http.StatusInternalServerError, "internal_error", "internal server error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func (a *API) loggerMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r)
		a.log.Info("http", "method", r.Method, "path", r.URL.Path, "status", ww.Status(), "duration_ms", time.Since(start).Milliseconds(), "request_id", middleware.GetReqID(r.Context()))
	})
}

func (a *API) handleHealthz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *API) handleReadyz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := a.store.Ping(ctx); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "not_ready", "error": "database unavailable"})
		return
	}
	if err := a.runtime.Ping(ctx); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "not_ready", "error": "runtime unavailable"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

func (a *API) handleVersion(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"version": version.Version, "commit": version.Commit})
}

type contextKey string

const (
	ctxUserKey    contextKey = "user"
	ctxSessionKey contextKey = "session"
)

func userFromContext(ctx context.Context) (store.User, bool) {
	u, ok := ctx.Value(ctxUserKey).(store.User)
	return u, ok
}

func (a *API) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw := auth.SessionTokenFromRequest(r)
		user, sess, err := a.auth.ResolveSession(r.Context(), raw)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "unauthorized", "authentication required")
			return
		}
		if isUnsafeMethod(r.Method) {
			if err := a.auth.ValidateCSRF(r); err != nil {
				writeError(w, http.StatusForbidden, "csrf_invalid", "invalid CSRF token")
				return
			}
		}
		ctx := context.WithValue(r.Context(), ctxUserKey, user)
		ctx = context.WithValue(ctx, ctxSessionKey, sess)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (a *API) requireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, ok := userFromContext(r.Context())
		if !ok || user.Role != store.RoleAdmin {
			writeError(w, http.StatusForbidden, "forbidden", "admin access required")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func isUnsafeMethod(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return false
	default:
		return true
	}
}

type authRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type authResponse struct {
	User      publicUser `json:"user"`
	CSRFToken string     `json:"csrf_token"`
}

type publicUser struct {
	ID        string     `json:"id"`
	Email     string     `json:"email"`
	Role      store.Role `json:"role"`
	CreatedAt time.Time  `json:"created_at"`
}

func toPublicUser(u store.User) publicUser {
	return publicUser{ID: u.ID, Email: u.Email, Role: u.Role, CreatedAt: u.CreatedAt}
}

func (a *API) handleSetup(w http.ResponseWriter, r *http.Request) {
	var req authRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if !validEmail(req.Email) || strings.TrimSpace(req.Password) == "" {
		writeError(w, http.StatusBadRequest, "validation_error", "valid email and password are required")
		return
	}
	count, err := a.store.CountUsers(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "could not check setup state")
		return
	}
	if count > 0 {
		writeError(w, http.StatusConflict, "setup_already_complete", "initial setup is already complete")
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		writeError(w, http.StatusBadRequest, "validation_error", err.Error())
		return
	}
	now := time.Now().UTC()
	u := store.User{ID: id.New(), Email: req.Email, PasswordHash: hash, Role: store.RoleAdmin, CreatedAt: now}
	if err := a.store.CreateUser(r.Context(), u); err != nil {
		if errors.Is(err, store.ErrAlreadyExists) {
			writeError(w, http.StatusConflict, "setup_already_complete", "initial setup is already complete")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", "could not create user")
		return
	}
	raw, csrf, err := a.auth.CreateSession(r.Context(), u.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "could not create session")
		return
	}
	a.auth.SetSessionCookies(w, raw, csrf)
	a.audit(r, &u.ID, "auth.setup", "user", u.ID, map[string]string{"email": u.Email})
	writeJSON(w, http.StatusCreated, authResponse{User: toPublicUser(u), CSRFToken: csrf})
}

func (a *API) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req authRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if !validEmail(req.Email) || req.Password == "" {
		writeError(w, http.StatusBadRequest, "validation_error", "valid email and password are required")
		return
	}
	ip := clientIP(r)
	user, raw, csrf, err := a.auth.Authenticate(r.Context(), req.Email, req.Password, ip)
	if err != nil {
		if errors.Is(err, auth.ErrInvalidCredentials) {
			a.audit(r, nil, "auth.login_failed", "user", req.Email, map[string]string{"email": req.Email})
			writeError(w, http.StatusUnauthorized, "invalid_credentials", "invalid email or password")
			return
		}
		if errors.Is(err, auth.ErrRateLimited) || strings.Contains(err.Error(), "rate limited") {
			writeError(w, http.StatusTooManyRequests, "rate_limited", "too many login attempts")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", "authentication failed")
		return
	}
	a.auth.SetSessionCookies(w, raw, csrf)
	a.audit(r, &user.ID, "auth.login", "user", user.ID, map[string]string{"email": user.Email})
	writeJSON(w, http.StatusOK, authResponse{User: toPublicUser(user), CSRFToken: csrf})
}

func (a *API) handleLogout(w http.ResponseWriter, r *http.Request) {
	raw := auth.SessionTokenFromRequest(r)
	_ = a.auth.RevokeSession(r.Context(), raw)
	a.auth.ClearSessionCookies(w)
	if user, ok := userFromContext(r.Context()); ok {
		a.audit(r, &user.ID, "auth.logout", "user", user.ID, nil)
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) handleMe(w http.ResponseWriter, r *http.Request) {
	user, _ := userFromContext(r.Context())
	writeJSON(w, http.StatusOK, toPublicUser(user))
}

type createAppRequest struct {
	Name          string            `json:"name"`
	Image         string            `json:"image"`
	Env           map[string]string `json:"env"`
	CPUMillis     int               `json:"cpu_millis"`
	MemoryMB      int               `json:"memory_mb"`
	RestartPolicy string            `json:"restart_policy"`
}

type appResponse struct {
	store.App
	Status *runtime.Status `json:"status,omitempty"`
}

func (a *API) handleListApps(w http.ResponseWriter, r *http.Request) {
	user, _ := userFromContext(r.Context())
	var (
		apps []store.App
		err  error
	)
	if user.Role == store.RoleAdmin {
		apps, err = a.store.ListApps(r.Context())
	} else {
		apps, err = a.store.ListAppsByOwner(r.Context(), user.ID)
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "could not list apps")
		return
	}
	if apps == nil {
		apps = []store.App{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": apps})
}

func (a *API) handleCreateApp(w http.ResponseWriter, r *http.Request) {
	user, _ := userFromContext(r.Context())
	var req createAppRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Image = strings.TrimSpace(req.Image)
	if req.RestartPolicy == "" {
		req.RestartPolicy = "unless-stopped"
	}
	if req.CPUMillis == 0 {
		req.CPUMillis = 500
	}
	if req.MemoryMB == 0 {
		req.MemoryMB = 256
	}
	if req.Env == nil {
		req.Env = map[string]string{}
	}
	now := time.Now().UTC()
	app := store.App{
		ID:            id.New(),
		OwnerID:       user.ID,
		Name:          req.Name,
		Image:         req.Image,
		Env:           req.Env,
		CPUMillis:     req.CPUMillis,
		MemoryMB:      req.MemoryMB,
		RestartPolicy: req.RestartPolicy,
		DesiredState:  "stopped",
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	spec := runtime.Spec{
		AppID:         app.ID,
		Name:          app.Name,
		Image:         app.Image,
		Env:           app.Env,
		CPUMillis:     app.CPUMillis,
		MemoryMB:      app.MemoryMB,
		RestartPolicy: app.RestartPolicy,
	}
	if err := runtime.ValidateSpec(spec); err != nil {
		writeError(w, http.StatusBadRequest, "validation_error", err.Error())
		return
	}

	runtimeID, err := a.runtime.Create(r.Context(), spec)
	if err != nil {
		a.recordDeployment(r.Context(), app.ID, user.ID, "create", "failed", "runtime create failed")
		a.audit(r, &user.ID, "app.create_failed", "app", app.ID, map[string]string{"name": app.Name, "image": app.Image, "error": "runtime create failed"})
		writeError(w, http.StatusBadGateway, "runtime_error", "failed to create runtime container")
		return
	}
	app.RuntimeID = runtimeID
	if err := a.store.CreateApp(r.Context(), app); err != nil {
		_ = a.runtime.Delete(r.Context(), runtimeID)
		a.recordDeployment(r.Context(), app.ID, user.ID, "create", "failed", "store error")
		writeError(w, http.StatusInternalServerError, "internal_error", "could not store app")
		return
	}
	a.recordDeployment(r.Context(), app.ID, user.ID, "create", "success", "")
	a.audit(r, &user.ID, "app.create", "app", app.ID, map[string]string{"name": app.Name, "image": app.Image})
	writeJSON(w, http.StatusCreated, app)
}

func (a *API) handleGetApp(w http.ResponseWriter, r *http.Request) {
	user, _ := userFromContext(r.Context())
	app, ok := a.loadAppForUser(w, r, user)
	if !ok {
		return
	}
	resp := appResponse{App: app}
	if app.RuntimeID != "" {
		st, err := a.runtime.Inspect(r.Context(), app.RuntimeID)
		if err == nil {
			resp.Status = &st
		}
	}
	writeJSON(w, http.StatusOK, resp)
}

func (a *API) handleStartApp(w http.ResponseWriter, r *http.Request) {
	a.handleAppAction(w, r, "start")
}
func (a *API) handleStopApp(w http.ResponseWriter, r *http.Request) { a.handleAppAction(w, r, "stop") }
func (a *API) handleRestartApp(w http.ResponseWriter, r *http.Request) {
	a.handleAppAction(w, r, "restart")
}

func (a *API) handleAppAction(w http.ResponseWriter, r *http.Request, action string) {
	user, _ := userFromContext(r.Context())
	app, ok := a.loadAppForUser(w, r, user)
	if !ok {
		return
	}
	if app.RuntimeID == "" {
		writeError(w, http.StatusConflict, "no_runtime", "app has no runtime container")
		return
	}
	var err error
	switch action {
	case "start":
		err = a.runtime.Start(r.Context(), app.RuntimeID)
		if err == nil {
			app.DesiredState = "running"
		}
	case "stop":
		err = a.runtime.Stop(r.Context(), app.RuntimeID)
		if err == nil {
			app.DesiredState = "stopped"
		}
	case "restart":
		err = a.runtime.Restart(r.Context(), app.RuntimeID)
		if err == nil {
			app.DesiredState = "running"
		}
	default:
		writeError(w, http.StatusBadRequest, "bad_request", "unknown action")
		return
	}
	if err != nil {
		a.recordDeployment(r.Context(), app.ID, user.ID, action, "failed", "runtime action failed")
		a.audit(r, &user.ID, "app."+action+"_failed", "app", app.ID, map[string]string{"error": "runtime action failed"})
		writeError(w, http.StatusBadGateway, "runtime_error", "runtime action failed")
		return
	}
	app.UpdatedAt = time.Now().UTC()
	if err := a.store.UpdateApp(r.Context(), app); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "could not update app state")
		return
	}
	a.recordDeployment(r.Context(), app.ID, user.ID, action, "success", "")
	a.audit(r, &user.ID, "app."+action, "app", app.ID, nil)
	writeJSON(w, http.StatusOK, app)
}

func (a *API) handleDeleteApp(w http.ResponseWriter, r *http.Request) {
	user, _ := userFromContext(r.Context())
	app, ok := a.loadAppForUser(w, r, user)
	if !ok {
		return
	}
	if app.RuntimeID != "" {
		if err := a.runtime.Delete(r.Context(), app.RuntimeID); err != nil {
			// If runtime is already gone, continue with DB deletion.
			if !errors.Is(err, runtime.ErrNotFound) {
				a.recordDeployment(r.Context(), app.ID, user.ID, "delete", "failed", "runtime delete failed")
				a.audit(r, &user.ID, "app.delete_failed", "app", app.ID, map[string]string{"error": "runtime delete failed"})
				writeError(w, http.StatusBadGateway, "runtime_error", "failed to delete runtime container")
				return
			}
		}
	}
	if err := a.store.DeleteApp(r.Context(), app.ID); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "app not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", "could not delete app")
		return
	}
	a.recordDeployment(r.Context(), app.ID, user.ID, "delete", "success", "")
	a.audit(r, &user.ID, "app.delete", "app", app.ID, map[string]string{"name": app.Name})
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) handleAppLogs(w http.ResponseWriter, r *http.Request) {
	user, _ := userFromContext(r.Context())
	app, ok := a.loadAppForUser(w, r, user)
	if !ok {
		return
	}
	if app.RuntimeID == "" {
		writeJSON(w, http.StatusOK, map[string]any{"lines": []string{}})
		return
	}
	lines := 100
	if v := strings.TrimSpace(r.URL.Query().Get("lines")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 || n > 1000 {
			writeError(w, http.StatusBadRequest, "validation_error", "lines must be an integer between 1 and 1000")
			return
		}
		lines = n
	}
	logs, err := a.runtime.Logs(r.Context(), app.RuntimeID, lines)
	if err != nil {
		if errors.Is(err, runtime.ErrNotFound) {
			writeError(w, http.StatusNotFound, "runtime_not_found", "runtime container not found")
			return
		}
		writeError(w, http.StatusBadGateway, "runtime_error", "failed to read logs")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"app_id": app.ID, "lines": logs})
}

func (a *API) handleListAudit(w http.ResponseWriter, r *http.Request) {
	limit := 100
	if v := strings.TrimSpace(r.URL.Query().Get("limit")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 || n > 500 {
			writeError(w, http.StatusBadRequest, "validation_error", "limit must be an integer between 1 and 500")
			return
		}
		limit = n
	}
	events, err := a.store.ListAuditEvents(r.Context(), limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "could not list audit events")
		return
	}
	if events == nil {
		events = []store.AuditEvent{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": events})
}

type createUserRequest struct {
	Email    string     `json:"email"`
	Password string     `json:"password"`
	Role     store.Role `json:"role"`
}

func (a *API) handleListUsers(w http.ResponseWriter, r *http.Request) {
	users, err := a.store.ListUsers(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "could not list users")
		return
	}
	out := make([]publicUser, 0, len(users))
	for _, u := range users {
		out = append(out, toPublicUser(u))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

func (a *API) handleCreateUser(w http.ResponseWriter, r *http.Request) {
	actor, _ := userFromContext(r.Context())
	var req createUserRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if !validEmail(req.Email) || strings.TrimSpace(req.Password) == "" {
		writeError(w, http.StatusBadRequest, "validation_error", "valid email and password are required")
		return
	}
	if req.Role != store.RoleAdmin && req.Role != store.RoleUser {
		writeError(w, http.StatusBadRequest, "validation_error", "role must be admin or user")
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		writeError(w, http.StatusBadRequest, "validation_error", err.Error())
		return
	}
	u := store.User{ID: id.New(), Email: req.Email, PasswordHash: hash, Role: req.Role, CreatedAt: time.Now().UTC()}
	if err := a.store.CreateUser(r.Context(), u); err != nil {
		if errors.Is(err, store.ErrAlreadyExists) {
			writeError(w, http.StatusConflict, "conflict", "user already exists")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", "could not create user")
		return
	}
	a.audit(r, &actor.ID, "user.create", "user", u.ID, map[string]string{"email": u.Email, "role": string(u.Role)})
	writeJSON(w, http.StatusCreated, toPublicUser(u))
}

func (a *API) loadAppForUser(w http.ResponseWriter, r *http.Request, user store.User) (store.App, bool) {
	appID := chi.URLParam(r, "id")
	if strings.TrimSpace(appID) == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "app id is required")
		return store.App{}, false
	}
	app, err := a.store.GetApp(r.Context(), appID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "app not found")
			return store.App{}, false
		}
		writeError(w, http.StatusInternalServerError, "internal_error", "could not load app")
		return store.App{}, false
	}
	if user.Role != store.RoleAdmin && app.OwnerID != user.ID {
		writeError(w, http.StatusNotFound, "not_found", "app not found")
		return store.App{}, false
	}
	return app, true
}

func (a *API) recordDeployment(ctx context.Context, appID, actorID, action, status, errMsg string) {
	d := store.Deployment{
		ID:        id.New(),
		AppID:     appID,
		ActorID:   actorID,
		Action:    action,
		Status:    status,
		Error:     errMsg,
		CreatedAt: time.Now().UTC(),
	}
	_ = a.store.CreateDeployment(ctx, d)
}

func (a *API) audit(r *http.Request, actorID *string, action, targetType, targetID string, metadata map[string]string) {
	if metadata == nil {
		metadata = map[string]string{}
	}
	e := store.AuditEvent{
		ID:         id.New(),
		ActorID:    actorID,
		Action:     action,
		TargetType: targetType,
		TargetID:   targetID,
		Metadata:   metadata,
		IP:         clientIP(r),
		RequestID:  middleware.GetReqID(r.Context()),
		CreatedAt:  time.Now().UTC(),
	}
	if err := a.store.CreateAuditEvent(r.Context(), e); err != nil {
		a.log.Error("audit write failed", "action", action, "error", err)
	}
}

func decodeJSON(r *http.Request, v any) error {
	defer r.Body.Close()
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

func validEmail(email string) bool {
	email = strings.TrimSpace(email)
	if email == "" || len(email) > 254 {
		return false
	}
	at := strings.IndexByte(email, '@')
	if at <= 0 || at >= len(email)-3 {
		return false
	}
	domain := email[at+1:]
	return strings.Contains(domain, ".") && !strings.ContainsAny(email, " \t\n\r")
}

func clientIP(r *http.Request) string {
	// middleware.RealIP already sets RemoteAddr when trusted headers are present.
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	return r.RemoteAddr
}
