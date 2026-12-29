package api

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Tiiker1/tigeros/internal/auth"
	"github.com/Tiiker1/tigeros/internal/runtime/mock"
	"github.com/Tiiker1/tigeros/internal/store/memory"
)

func TestDashboardStaticServing(t *testing.T) {
	webDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(webDir, "index.html"), []byte("<html>dashboard</html>"), 0o644); err != nil {
		t.Fatal(err)
	}
	assets := filepath.Join(webDir, "assets")
	if err := os.Mkdir(assets, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(assets, "app.js"), []byte("console.log(1)"), 0o644); err != nil {
		t.Fatal(err)
	}

	st := memory.New()
	a := New(Config{
		Store:   st,
		Auth:    auth.NewService(st, false),
		Runtime: mock.New(),
		WebDir:  webDir,
	})
	h := a.Router()

	rr := doJSON(t, h, http.MethodGet, "/", nil, nil, "")
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), "dashboard") {
		t.Fatalf("index: %d %s", rr.Code, rr.Body.String())
	}
	if rr.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("missing security header")
	}

	rr = doJSON(t, h, http.MethodGet, "/assets/app.js", nil, nil, "")
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), "console.log") {
		t.Fatalf("asset: %d %s", rr.Code, rr.Body.String())
	}

	// Unknown client-side routes fall back to index.html.
	rr = doJSON(t, h, http.MethodGet, "/apps/abc", nil, nil, "")
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), "dashboard") {
		t.Fatalf("spa fallback: %d %s", rr.Code, rr.Body.String())
	}

	// Unknown API routes must not return HTML.
	rr = doJSON(t, h, http.MethodGet, "/api/v1/does-not-exist", nil, nil, "")
	if rr.Code != http.StatusNotFound || strings.Contains(rr.Body.String(), "<html") {
		t.Fatalf("unknown api route: %d %s", rr.Code, rr.Body.String())
	}

	// Symlink escapes must be rejected.
	outside := filepath.Join(t.TempDir(), "secret.txt")
	if err := os.WriteFile(outside, []byte("secret"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(webDir, "leak.txt")); err == nil {
		rr = doJSON(t, h, http.MethodGet, "/leak.txt", nil, nil, "")
		if rr.Code == http.StatusOK && strings.Contains(rr.Body.String(), "secret") {
			t.Fatalf("symlink escape served secret: %s", rr.Body.String())
		}
	}
}
