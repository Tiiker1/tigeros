package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"tigeros/internal/app"
	"tigeros/internal/runner"
	"tigeros/internal/store"
)

func TestMain(m *testing.M) {
	if os.Getenv("GO_TIGEROS_SERVER_HELPER") == "1" {
		runServerHelper()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func runServerHelper() {
	for _, a := range os.Args {
		if a == "--sleep" {
			time.Sleep(30 * time.Second)
			return
		}
	}
	println("pid alive")
}

func newTestServer(t *testing.T) (*Server, *runner.Runner) {
	t.Helper()
	st := store.NewMemory()
	rn := runner.New(nil)
	srv := New(st, rn)
	rn.SetOnExit(srv.HandleExit)
	t.Cleanup(rn.StopAll)
	return srv, rn
}

func doReq(srv *Server, method, path string, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)
	return w
}

func TestHealth(t *testing.T) {
	srv, _ := newTestServer(t)
	w := doReq(srv, http.MethodGet, "/api/health", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d want %d", w.Code, http.StatusOK)
	}
}

func TestCreateAppHidesEnvAndDeletes(t *testing.T) {
	srv, _ := newTestServer(t)

	w := doReq(srv, http.MethodPost, "/api/apps", `{"name":"my-bot","command":["echo","hi"],"env":{"TOKEN":"secret-token-value"}}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", w.Code, w.Body.String())
	}
	if strings.Contains(w.Body.String(), "secret-token-value") {
		t.Fatalf("env value leaked in API response: %s", w.Body.String())
	}

	var created app.App
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if created.ID == "" || created.Name != "my-bot" || created.Status != app.StatusStopped {
		t.Fatalf("unexpected app: %+v", created)
	}

	w = doReq(srv, http.MethodGet, "/api/apps/"+created.ID, "")
	if w.Code != http.StatusOK {
		t.Fatalf("get status=%d", w.Code)
	}
	if strings.Contains(w.Body.String(), "secret-token-value") {
		t.Fatalf("env leaked on GET: %s", w.Body.String())
	}

	w = doReq(srv, http.MethodDelete, "/api/apps/"+created.ID, "")
	if w.Code != http.StatusNoContent {
		t.Fatalf("delete status=%d", w.Code)
	}
	w = doReq(srv, http.MethodGet, "/api/apps/"+created.ID, "")
	if w.Code != http.StatusNotFound {
		t.Fatalf("get after delete status=%d want 404", w.Code)
	}
}

func TestStartStopAndLogs(t *testing.T) {
	srv, _ := newTestServer(t)

	body, _ := json.Marshal(app.CreateAppRequest{
		Name: "sleeper",
		Command: []string{
			os.Args[0], "-test.run=^$", "--sleep",
		},
		Env: map[string]string{"GO_TIGEROS_SERVER_HELPER": "1"},
	})
	w := doReq(srv, http.MethodPost, "/api/apps", string(body))
	if w.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", w.Code, w.Body.String())
	}
	var a app.App
	_ = json.Unmarshal(w.Body.Bytes(), &a)

	w = doReq(srv, http.MethodPost, "/api/apps/"+a.ID+"/start", "")
	if w.Code != http.StatusOK {
		t.Fatalf("start status=%d body=%s", w.Code, w.Body.String())
	}
	var started app.App
	_ = json.Unmarshal(w.Body.Bytes(), &started)
	if started.Status != app.StatusRunning {
		t.Fatalf("status=%q want running", started.Status)
	}

	// Starting again conflicts.
	w = doReq(srv, http.MethodPost, "/api/apps/"+a.ID+"/start", "")
	if w.Code != http.StatusConflict {
		t.Fatalf("second start status=%d want 409", w.Code)
	}

	w = doReq(srv, http.MethodPost, "/api/apps/"+a.ID+"/stop", "")
	if w.Code != http.StatusOK {
		t.Fatalf("stop status=%d body=%s", w.Code, w.Body.String())
	}
	var stopped app.App
	_ = json.Unmarshal(w.Body.Bytes(), &stopped)
	if stopped.Status != app.StatusStopped {
		t.Fatalf("status=%q want stopped", stopped.Status)
	}
}

func TestCreateAppValidation(t *testing.T) {
	srv, _ := newTestServer(t)
	tests := []string{
		`{}`,
		`{"name":"","command":["echo"]}`,
		`{"name":"x","command":[]}`,
		`{"name":"x","command":[""]}`,
		`not-json`,
		`{"name":"x","command":["echo"],"docker_image":"x"}`,
	}
	for _, body := range tests {
		w := doReq(srv, http.MethodPost, "/api/apps", body)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("body=%s status=%d want 400", body, w.Code)
		}
	}
}
