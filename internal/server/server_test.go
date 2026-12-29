package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func newTestServer(t *testing.T) *Server {
	t.Helper()
	s, err := New(filepath.Join(t.TempDir(), "data"))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(s.Close)
	return s
}

func doReq(s *Server, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	w := httptest.NewRecorder()
	s.ServeHTTP(w, req)
	return w
}

func TestDashboardServed(t *testing.T) {
	s := newTestServer(t)
	w := doReq(s, http.MethodGet, "/", "")
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "TigerOS") {
		t.Fatalf("dashboard status=%d", w.Code)
	}
	w = doReq(s, http.MethodGet, "/does-not-exist", "")
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

func TestCreateValidation(t *testing.T) {
	s := newTestServer(t)
	for _, body := range []string{
		`{}`,
		`{"name":"x","dir":"/nonexistent-folder-xyz-123"}`,
		`{"name":"x","dir":` + dirJSON(t) + `,"entry":"../escape.js"}`,
		`{"name":"x","dir":` + dirJSON(t) + `,"runtime":"docker"}`,
		`not-json`,
	} {
		w := doReq(s, http.MethodPost, "/api/apps", body)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("body=%s got status=%d want 400", body, w.Code)
		}
	}
}

func dirJSON(t *testing.T) string {
	t.Helper()
	b, _ := json.Marshal(t.TempDir())
	return string(b)
}

func TestNodeAppLifecycleAndPersistence(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node not installed; skipping real Node process test")
	}

	dataDir := filepath.Join(t.TempDir(), "data")
	s, err := New(dataDir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer s.Close()

	appDir := t.TempDir()
	js := `console.log("TOKEN=" + process.env.MY_TOKEN); setInterval(() => {}, 1000);`
	if err := os.WriteFile(filepath.Join(appDir, "bot.js"), []byte(js), 0o600); err != nil {
		t.Fatal(err)
	}

	createBody := `{"name":"my-bot","dir":` + jsonString(appDir) + `,"entry":"bot.js","env":{"MY_TOKEN":"secret-token-999"}}`
	w := doReq(s, http.MethodPost, "/api/apps", createBody)
	if w.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", w.Code, w.Body.String())
	}
	if strings.Contains(w.Body.String(), "secret-token-999") {
		t.Fatalf("env secret leaked in response: %s", w.Body.String())
	}
	var created appView
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.Runtime != "node" || created.Entry != "bot.js" || created.Running {
		t.Fatalf("unexpected created view: %+v", created)
	}

	// Reload from disk into a new instance; definition persists, process is stopped.
	s2, err := New(dataDir)
	if err != nil {
		t.Fatalf("reload New: %v", err)
	}
	w2 := doReq(s2, http.MethodGet, "/api/apps", "")
	if w2.Code != http.StatusOK || !strings.Contains(w2.Body.String(), `"id":"`+created.ID+`"`) {
		t.Fatalf("persisted app missing after reload: %s", w2.Body.String())
	}
	if strings.Contains(w2.Body.String(), "secret-token-999") {
		t.Fatalf("env secret leaked in list after reload")
	}
	s2.Close()

	// Start
	w = doReq(s, http.MethodPost, "/api/apps/"+created.ID+"/start", "")
	if w.Code != http.StatusOK {
		t.Fatalf("start status=%d body=%s", w.Code, w.Body.String())
	}

	// Logs eventually show env value
	deadline := time.Now().Add(8 * time.Second)
	seen := false
	for time.Now().Before(deadline) {
		w = doReq(s, http.MethodGet, "/api/apps/"+created.ID+"/logs", "")
		if strings.Contains(w.Body.String(), "TOKEN=secret-token-999") {
			seen = true
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if !seen {
		t.Fatal("expected app output in logs before timeout")
	}

	// Starting again -> 409
	w = doReq(s, http.MethodPost, "/api/apps/"+created.ID+"/start", "")
	if w.Code != http.StatusConflict {
		t.Fatalf("second start status=%d want 409", w.Code)
	}

	// Stop
	w = doReq(s, http.MethodPost, "/api/apps/"+created.ID+"/stop", "")
	if w.Code != http.StatusOK {
		t.Fatalf("stop status=%d body=%s", w.Code, w.Body.String())
	}
	var stopped appView
	_ = json.Unmarshal(w.Body.Bytes(), &stopped)
	if stopped.Running {
		t.Fatal("app should be stopped after /stop")
	}

	// Delete
	w = doReq(s, http.MethodDelete, "/api/apps/"+created.ID, "")
	if w.Code != http.StatusNoContent {
		t.Fatalf("delete status=%d", w.Code)
	}
	w = doReq(s, http.MethodGet, "/api/apps", "")
	if strings.TrimSpace(w.Body.String()) != "[]" {
		t.Fatalf("expected empty app list, got %s", w.Body.String())
	}
}

func TestCrashedAppShowsNotRunning(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node not installed")
	}
	s := newTestServer(t)
	appDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(appDir, "index.js"), []byte(`console.log("bye"); process.exit(1);`), 0o600); err != nil {
		t.Fatal(err)
	}

	w := doReq(s, http.MethodPost, "/api/apps", `{"name":"crasher","dir":`+jsonString(appDir)+`}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", w.Code, w.Body.String())
	}
	var a appView
	_ = json.Unmarshal(w.Body.Bytes(), &a)

	w = doReq(s, http.MethodPost, "/api/apps/"+a.ID+"/start", "")
	if w.Code != http.StatusOK {
		t.Fatalf("start status=%d body=%s", w.Code, w.Body.String())
	}

	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		w = doReq(s, http.MethodGet, "/api/apps", "")
		var list []appView
		_ = json.Unmarshal(w.Body.Bytes(), &list)
		if len(list) == 1 && !list[0].Running {
			w = doReq(s, http.MethodGet, "/api/apps/"+a.ID+"/logs", "")
			if !strings.Contains(w.Body.String(), "bye") {
				t.Fatalf("expected app log output, got %s", w.Body.String())
			}
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatal("crashed app still reported running")
}

func jsonString(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}
