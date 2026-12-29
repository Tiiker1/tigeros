package server

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"tigeros/internal/app"
	"tigeros/internal/runner"
	"tigeros/internal/store"
)

type Server struct {
	store  store.Store
	runner *runner.Runner
	mux    *http.ServeMux
}

func New(st store.Store, rn *runner.Runner) *Server {
	s := &Server{store: st, runner: rn, mux: http.NewServeMux()}
	s.routes()
	return s
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /api/health", s.handleHealth)
	s.mux.HandleFunc("GET /api/apps", s.handleListApps)
	s.mux.HandleFunc("POST /api/apps", s.handleCreateApp)
	s.mux.HandleFunc("GET /api/apps/{id}", s.handleGetApp)
	s.mux.HandleFunc("DELETE /api/apps/{id}", s.handleDeleteApp)
	s.mux.HandleFunc("POST /api/apps/{id}/start", s.handleStartApp)
	s.mux.HandleFunc("POST /api/apps/{id}/stop", s.handleStopApp)
	s.mux.HandleFunc("GET /api/apps/{id}/logs", s.handleAppLogs)
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

// HandleExit updates app status when a started process exits on its own.
func (s *Server) HandleExit(id string, exitCode int) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	status := app.StatusStopped
	if exitCode != 0 {
		status = app.StatusError
	}
	if _, err := s.store.SetAppStatus(ctx, id, status); err != nil && !errors.Is(err, store.ErrNotFound) {
		log.Printf("update status after exit for app %s: %v", id, err)
	}
}

type apiError struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, apiError{Error: msg})
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleListApps(w http.ResponseWriter, r *http.Request) {
	apps, err := s.store.ListApps(r.Context())
	if err != nil {
		log.Printf("list apps: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, apps)
}

func (s *Server) handleCreateApp(w http.ResponseWriter, r *http.Request) {
	var req app.CreateAppRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	req = req.Normalized()
	if err := req.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	now := time.Now().UTC()
	a := app.App{
		ID:        uuid.NewString(),
		Name:      req.Name,
		Command:   req.Command,
		WorkDir:   req.WorkDir,
		Env:       req.Env,
		Status:    app.StatusStopped,
		CreatedAt: now,
		UpdatedAt: now,
	}

	created, err := s.store.CreateApp(r.Context(), a)
	if err != nil {
		log.Printf("create app: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (s *Server) getApp(w http.ResponseWriter, r *http.Request) (app.App, bool) {
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		writeError(w, http.StatusBadRequest, "missing id")
		return app.App{}, false
	}
	a, err := s.store.GetApp(r.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "app not found")
			return app.App{}, false
		}
		log.Printf("get app %s: %v", id, err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return app.App{}, false
	}
	return a, true
}

func (s *Server) handleGetApp(w http.ResponseWriter, r *http.Request) {
	a, ok := s.getApp(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, a)
}

func (s *Server) handleDeleteApp(w http.ResponseWriter, r *http.Request) {
	a, ok := s.getApp(w, r)
	if !ok {
		return
	}
	if err := s.runner.Stop(a.ID); err != nil {
		log.Printf("stop app %s before delete: %v", a.ID, err)
	}
	if err := s.store.DeleteApp(r.Context(), a.ID); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "app not found")
			return
		}
		log.Printf("delete app %s: %v", a.ID, err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleStartApp(w http.ResponseWriter, r *http.Request) {
	a, ok := s.getApp(w, r)
	if !ok {
		return
	}
	err := s.runner.Start(a.ID, runner.Spec{
		Command: a.Command,
		WorkDir: a.WorkDir,
		Env:     a.Env,
	})
	if err != nil {
		if errors.Is(err, runner.ErrAlreadyRunning) {
			writeError(w, http.StatusConflict, err.Error())
			return
		}
		// Runner errors describe missing executables or start failures, not secrets.
		_, _ = s.store.SetAppStatus(r.Context(), a.ID, app.StatusError)
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	updated, err := s.store.SetAppStatus(r.Context(), a.ID, app.StatusRunning)
	if err != nil {
		log.Printf("set running status for %s: %v", a.ID, err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) handleStopApp(w http.ResponseWriter, r *http.Request) {
	a, ok := s.getApp(w, r)
	if !ok {
		return
	}
	if err := s.runner.Stop(a.ID); err != nil {
		log.Printf("stop app %s: %v", a.ID, err)
		writeError(w, http.StatusInternalServerError, "failed to stop app")
		return
	}
	updated, err := s.store.SetAppStatus(r.Context(), a.ID, app.StatusStopped)
	if err != nil {
		log.Printf("set stopped status for %s: %v", a.ID, err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) handleAppLogs(w http.ResponseWriter, r *http.Request) {
	a, ok := s.getApp(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"logs": s.runner.Logs(a.ID)})
}
