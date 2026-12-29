package server

import (
	_ "embed"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed index.html
var dashboardHTML []byte

type Server struct {
	mu      sync.Mutex
	nextID  int
	apps    map[string]*appEntry
	dataDir string
	mux     *http.ServeMux
}

// New creates a TigerOS server. App definitions are saved in dataDir/apps.json
// (running processes themselves always start stopped when TigerOS starts).
func New(dataDir string) (*Server, error) {
	s := &Server{
		nextID:  1,
		apps:    map[string]*appEntry{},
		dataDir: dataDir,
		mux:     http.NewServeMux(),
	}
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return nil, err
	}
	if err := s.load(); err != nil {
		return nil, err
	}
	s.routes()
	return s, nil
}

// Close stops all running child processes.
func (s *Server) Close() {
	s.mu.Lock()
	running := []*appEntry{}
	for _, e := range s.apps {
		if e.running() {
			running = append(running, e)
		}
	}
	s.mu.Unlock()

	for _, e := range running {
		_ = s.stopEntry(e)
	}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(dashboardHTML)
	})
	s.mux.HandleFunc("GET /api/apps", s.listApps)
	s.mux.HandleFunc("POST /api/apps", s.createApp)
	s.mux.HandleFunc("DELETE /api/apps/{id}", s.deleteApp)
	s.mux.HandleFunc("POST /api/apps/{id}/start", s.startApp)
	s.mux.HandleFunc("POST /api/apps/{id}/stop", s.stopApp)
	s.mux.HandleFunc("GET /api/apps/{id}/logs", s.appLogs)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

type createRequest struct {
	Name    string            `json:"name"`
	Dir     string            `json:"dir"`
	Entry   string            `json:"entry"`
	Runtime string            `json:"runtime"`
	Env     map[string]string `json:"env"`
}

func validateCreate(req *createRequest) (string, string, error) {
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		return "", "", errors.New("name is required")
	}
	if len(req.Name) > 80 {
		return "", "", errors.New("name is too long (max 80 characters)")
	}
	if req.Runtime == "" {
		req.Runtime = "node"
	}
	if req.Runtime != "node" {
		return "", "", errors.New("only the node runtime is supported right now")
	}

	dir := strings.TrimSpace(req.Dir)
	if dir == "" {
		return "", "", errors.New("folder path is required")
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", "", errors.New("invalid folder path")
	}
	st, err := os.Stat(abs)
	if err != nil || !st.IsDir() {
		return "", "", errors.New("folder does not exist: " + abs)
	}

	entry := strings.TrimSpace(req.Entry)
	if entry == "" {
		entry = "index.js"
	}
	clean := filepath.Clean(entry)
	if filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", "", errors.New("entry must be a file inside the app folder")
	}

	for k := range req.Env {
		if strings.TrimSpace(k) == "" || strings.Contains(k, "=") {
			return "", "", errors.New("invalid env variable name")
		}
	}
	return abs, clean, nil
}

func (s *Server) listApps(w http.ResponseWriter, _ *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	views := make([]appView, 0, len(s.apps))
	for _, e := range s.apps {
		views = append(views, e.view())
	}
	sort.Slice(views, func(i, j int) bool {
		a, _ := strconv.Atoi(views[i].ID)
		b, _ := strconv.Atoi(views[j].ID)
		return a < b
	})
	writeJSON(w, http.StatusOK, views)
}

func (s *Server) createApp(w http.ResponseWriter, r *http.Request) {
	var req createRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	dir, entry, err := validateCreate(&req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	id := strconv.Itoa(s.nextID)
	s.nextID++
	e := &appEntry{
		ID:      id,
		Name:    req.Name,
		Runtime: req.Runtime,
		Dir:     dir,
		Entry:   entry,
		Env:     req.Env,
		logs:    &logBuffer{},
	}
	s.apps[id] = e
	if err := s.saveLocked(); err != nil {
		delete(s.apps, id)
		writeError(w, http.StatusInternalServerError, "failed to save app list")
		return
	}
	writeJSON(w, http.StatusCreated, e.view())
}

func (s *Server) findApp(w http.ResponseWriter, r *http.Request) (*appEntry, bool) {
	id := r.PathValue("id")
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.apps[id]
	if !ok {
		writeError(w, http.StatusNotFound, "app not found")
		return nil, false
	}
	return e, true
}

func (s *Server) deleteApp(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	s.mu.Lock()
	e, ok := s.apps[id]
	s.mu.Unlock()
	if !ok {
		writeError(w, http.StatusNotFound, "app not found")
		return
	}
	_ = s.stopEntry(e)

	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.apps, id)
	if err := s.saveLocked(); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save app list")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) startApp(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()

	e, ok := s.apps[r.PathValue("id")]
	if !ok {
		writeError(w, http.StatusNotFound, "app not found")
		return
	}
	if e.running() {
		writeError(w, http.StatusConflict, "app is already running")
		return
	}
	cmd, err := e.buildCommand()
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if e.logs == nil {
		e.logs = &logBuffer{}
	}
	cmd.Stdout = e.logs
	cmd.Stderr = e.logs
	setProcAttrs(cmd)
	if err := cmd.Start(); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to start process: "+err.Error())
		return
	}
	assignToJob(cmd.Process)
	done := make(chan struct{})
	e.cmd = cmd
	e.done = done
	logs := e.logs
	_, _ = logs.Write([]byte("\n[tigeros] starting " + cmd.Path + " " + e.Entry + "\n"))

	go func() {
		err := cmd.Wait()
		if err != nil {
			_, _ = logs.Write([]byte("\n[tigeros] process exited: " + err.Error() + "\n"))
		} else {
			_, _ = logs.Write([]byte("\n[tigeros] process stopped\n"))
		}
		close(done)
	}()

	writeJSON(w, http.StatusOK, e.view())
}

func (s *Server) stopApp(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	e, ok := s.apps[r.PathValue("id")]
	s.mu.Unlock()
	if !ok {
		writeError(w, http.StatusNotFound, "app not found")
		return
	}
	if err := s.stopEntry(e); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to stop process")
		return
	}
	s.mu.Lock()
	view := e.view()
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, view)
}

func (s *Server) stopEntry(e *appEntry) error {
	s.mu.Lock()
	if !e.running() {
		s.mu.Unlock()
		return nil
	}
	done := e.done
	p := e.cmd.Process
	s.mu.Unlock()

	_ = terminate(p)
	select {
	case <-done:
		return nil
	case <-time.After(5 * time.Second):
		_ = killProcess(p)
		<-done
		return nil
	}
}

func (s *Server) appLogs(w http.ResponseWriter, r *http.Request) {
	e, ok := s.findApp(w, r)
	if !ok {
		return
	}
	s.mu.Lock()
	logs := e.logs
	s.mu.Unlock()
	out := ""
	if logs != nil {
		out = logs.String()
	}
	writeJSON(w, http.StatusOK, map[string]string{"logs": out})
}

func (s *Server) load() error {
	path := filepath.Join(s.dataDir, "apps.json")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	var list []*appEntry
	if err := json.Unmarshal(data, &list); err != nil {
		return err
	}
	for _, e := range list {
		if e.ID == "" || e.Runtime != "node" {
			continue
		}
		e.logs = &logBuffer{}
		s.apps[e.ID] = e
		if n, err := strconv.Atoi(e.ID); err == nil && n >= s.nextID {
			s.nextID = n + 1
		}
	}
	return nil
}

func (s *Server) saveLocked() error {
	list := make([]*appEntry, 0, len(s.apps))
	for _, e := range s.apps {
		list = append(list, e)
	}
	sort.Slice(list, func(i, j int) bool {
		a, _ := strconv.Atoi(list[i].ID)
		b, _ := strconv.Atoi(list[j].ID)
		return a < b
	})
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	tmp := filepath.Join(s.dataDir, "apps.json.tmp")
	final := filepath.Join(s.dataDir, "apps.json")
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, final)
}
