package main

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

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

func TestServeFinishesInFlightRequestOnShutdown(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	started := make(chan struct{})
	release := make(chan struct{})
	var releaseOnce sync.Once
	releaseHandler := func() { releaseOnce.Do(func() { close(release) }) }
	t.Cleanup(releaseHandler)
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(started)
		<-release
		_, _ = w.Write([]byte("done"))
	})}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	served := make(chan error, 1)
	go func() { served <- serve(ctx, srv, ln) }()

	type result struct {
		body string
		err  error
	}
	got := make(chan result, 1)
	go func() {
		resp, err := http.Get("http://" + ln.Addr().String())
		if err != nil {
			got <- result{err: err}
			return
		}
		defer resp.Body.Close()
		b, err := io.ReadAll(resp.Body)
		got <- result{string(b), err}
	}()

	<-started
	cancel()
	select {
	case err := <-served:
		t.Fatalf("serve returned %v while a request was in flight", err)
	case <-time.After(100 * time.Millisecond):
	}
	releaseHandler()

	if r := <-got; r.err != nil || r.body != "done" {
		t.Fatalf("in-flight request = %q, %v; want %q, nil", r.body, r.err, "done")
	}
	if err := <-served; err != nil {
		t.Errorf("serve = %v, want nil", err)
	}
}

func TestServeReturnsListenerError(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ln.Close()
	if err := serve(context.Background(), &http.Server{}, ln); err == nil {
		t.Error("serve on a closed listener returned nil, want an error")
	}
}

func TestRunStopsWhenContextIsCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := run(ctx, "127.0.0.1:0", ""); err != nil {
		t.Errorf("run = %v, want nil", err)
	}
}

func TestRunReportsListenError(t *testing.T) {
	if err := run(context.Background(), "127.0.0.1:not-a-port", ""); err == nil {
		t.Error("run with a bad address returned nil, want an error")
	}
}
