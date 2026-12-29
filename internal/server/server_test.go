package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"tigeros/internal/app"
	"tigeros/internal/store"
)

func TestHealth(t *testing.T) {
	srv := New(store.NewMemory())
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d want %d", w.Code, http.StatusOK)
	}
}

func TestCreateListGetDeleteApp(t *testing.T) {
	srv := New(store.NewMemory())

	body := bytes.NewBufferString(`{"name":"my-bot","image":"ghcr.io/example/bot:latest","env":{"TOKEN":"abc"}}`)
	req := httptest.NewRequest(http.MethodPost, "/api/apps", body)
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", w.Code, w.Body.String())
	}

	var created app.App
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if created.ID == "" || created.Name != "my-bot" || created.Image != "ghcr.io/example/bot:latest" {
		t.Fatalf("unexpected app: %+v", created)
	}
	if created.Status != app.StatusStopped {
		t.Fatalf("status=%q want stopped", created.Status)
	}
	if created.Env["TOKEN"] != "abc" {
		t.Fatalf("env not preserved: %+v", created.Env)
	}

	// list
	req = httptest.NewRequest(http.MethodGet, "/api/apps", nil)
	w = httptest.NewRecorder()
	srv.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("list status=%d", w.Code)
	}
	var list []app.App
	if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil {
		t.Fatalf("unmarshal list: %v", err)
	}
	if len(list) != 1 || list[0].ID != created.ID {
		t.Fatalf("unexpected list: %+v", list)
	}

	// get
	req = httptest.NewRequest(http.MethodGet, "/api/apps/"+created.ID, nil)
	w = httptest.NewRecorder()
	srv.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("get status=%d body=%s", w.Code, w.Body.String())
	}

	// delete
	req = httptest.NewRequest(http.MethodDelete, "/api/apps/"+created.ID, nil)
	w = httptest.NewRecorder()
	srv.ServeHTTP(w, req)
	if w.Code != http.StatusNoContent {
		t.Fatalf("delete status=%d body=%s", w.Code, w.Body.String())
	}

	// get after delete
	req = httptest.NewRequest(http.MethodGet, "/api/apps/"+created.ID, nil)
	w = httptest.NewRecorder()
	srv.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("get after delete status=%d want 404", w.Code)
	}
}

func TestCreateAppValidation(t *testing.T) {
	srv := New(store.NewMemory())
	tests := []string{
		`{}`,
		`{"name":"","image":"x"}`,
		`{"name":"x","image":""}`,
		`{"name":"x"}`,
		`not-json`,
	}
	for _, body := range tests {
		req := httptest.NewRequest(http.MethodPost, "/api/apps", bytes.NewBufferString(body))
		w := httptest.NewRecorder()
		srv.ServeHTTP(w, req)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("body=%s status=%d want 400", body, w.Code)
		}
	}
}
