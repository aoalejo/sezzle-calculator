package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aoalejo/sezzle-calculator/backend/internal/httpapi"
)

func TestEnvOrFallsBackWhenUnset(t *testing.T) {
	const key = "CALC_TEST_PORT_UNSET"
	if got := envOr(key, "8080"); got != "8080" {
		t.Errorf("envOr(unset) = %q, want %q", got, "8080")
	}
}

func TestEnvOrFallsBackWhenEmpty(t *testing.T) {
	const key = "CALC_TEST_PORT_EMPTY"
	t.Setenv(key, "")
	if got := envOr(key, "8080"); got != "8080" {
		t.Errorf("envOr(empty) = %q, want %q", got, "8080")
	}
}

func TestEnvOrUsesValueWhenSet(t *testing.T) {
	const key = "CALC_TEST_PORT_SET"
	t.Setenv(key, "9090")
	if got := envOr(key, "8080"); got != "9090" {
		t.Errorf("envOr(set) = %q, want %q", got, "9090")
	}
}

func TestHealthThroughHandler(t *testing.T) {
	rec := httptest.NewRecorder()
	httpapi.NewHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Body.String(); got != `{"status":"ok"}` {
		t.Errorf("body = %q, want %q", got, `{"status":"ok"}`)
	}
}

func writeFile(t *testing.T, name, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func newStaticDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "index.html"), "<!doctype html><title>calc</title>")
	writeFile(t, filepath.Join(dir, "assets", "app.js"), "console.log('calc');")
	if err := os.Mkdir(filepath.Join(dir, "empty"), 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

func get(t *testing.T, h http.Handler, target string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
	return rec
}

func TestStaticServesIndexAtRoot(t *testing.T) {
	h := newHandler(newStaticDir(t))
	rec := get(t, h, "/")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if !strings.Contains(rec.Body.String(), "<title>calc</title>") {
		t.Errorf("body = %q, want index.html", rec.Body.String())
	}
}

func TestStaticServesAssets(t *testing.T) {
	h := newHandler(newStaticDir(t))
	rec := get(t, h, "/assets/app.js")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Body.String(); got != "console.log('calc');" {
		t.Errorf("body = %q, want the file content", got)
	}
}

func TestStaticMissingFileIs404(t *testing.T) {
	h := newHandler(newStaticDir(t))
	if rec := get(t, h, "/missing.js"); rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestStaticDirectoryWithoutIndexHasNoListing(t *testing.T) {
	h := newHandler(newStaticDir(t))
	rec := get(t, h, "/empty/")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
	if strings.Contains(rec.Body.String(), "<pre>") {
		t.Errorf("body contains a directory listing: %q", rec.Body.String())
	}
}

func TestAPIUnderStaticHandler(t *testing.T) {
	h := newHandler(newStaticDir(t))
	rec := get(t, h, "/api/health")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Body.String(); got != `{"status":"ok"}` {
		t.Errorf("body = %q, want %q", got, `{"status":"ok"}`)
	}
}

func TestUnknownAPIPathIsJSON404(t *testing.T) {
	h := newHandler(newStaticDir(t))
	rec := get(t, h, "/api/nope")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
	if !strings.HasPrefix(rec.Body.String(), `{"error"`) {
		t.Errorf("body = %q, want a JSON error", rec.Body.String())
	}
}

func TestNoStaticDirRootIsJSON404(t *testing.T) {
	h := newHandler("")
	rec := get(t, h, "/")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
	if !strings.HasPrefix(rec.Body.String(), `{"error"`) {
		t.Errorf("body = %q, want a JSON error", rec.Body.String())
	}
}

func TestStaticRejectsOtherMethods(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<html></html>"), 0o644); err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	newHandler(dir).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/", nil))
	if rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") != "GET, HEAD" {
		t.Fatalf("status = %d, Allow = %q; want 405 and GET, HEAD", rec.Code, rec.Header().Get("Allow"))
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Errorf("Content-Type = %q", got)
	}
}
