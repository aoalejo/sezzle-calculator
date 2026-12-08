// Command server runs the calculator REST API and, when STATIC_DIR is set,
// serves the built frontend from the same origin.
package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path"
	"strings"
	"syscall"
	"time"

	"github.com/aoalejo/sezzle-calculator/backend/internal/httpapi"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, ":"+envOr("PORT", "8080"), envOr("STATIC_DIR", "")); err != nil {
		log.Fatal(err)
	}
}

// run serves the calculator on addr until ctx is cancelled.
func run(ctx context.Context, addr, staticDir string) error {
	srv := &http.Server{
		Addr:              addr,
		Handler:           newHandler(staticDir),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
	}
	ln, err := net.Listen("tcp", srv.Addr)
	if err != nil {
		return err
	}
	log.Printf("calculator listening on %s (static dir %q)", ln.Addr(), staticDir)
	return serve(ctx, srv, ln)
}

// shutdownTimeout stays under the 10 s that docker stop waits before SIGKILL.
const shutdownTimeout = 8 * time.Second

// serve runs srv on ln until ctx is cancelled, then stops accepting
// connections and waits up to shutdownTimeout for in-flight requests. It
// returns nil after a clean shutdown.
func serve(ctx context.Context, srv *http.Server, ln net.Listener) error {
	errc := make(chan error, 1)
	go func() { errc <- srv.Serve(ln) }()
	select {
	case err := <-errc:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
	}
	log.Print("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return err
	}
	if err := <-errc; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// newHandler returns the API handler alone when staticDir is empty. Otherwise
// "/api" and every path under "/api/" go to the API, and everything else is
// served from staticDir. It does not use http.ServeMux: a "GET /" pattern next
// to "/api/" panics, and ServeMux redirects unclean paths.
func newHandler(staticDir string) http.Handler {
	api := httpapi.NewHandler()
	if staticDir == "" {
		return api
	}
	files := http.FileServer(noListingFS{http.Dir(staticDir)})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api" || strings.HasPrefix(r.URL.Path, "/api/") {
			api.ServeHTTP(w, r)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusMethodNotAllowed)
			_, _ = w.Write([]byte(`{"error":{"code":"METHOD_NOT_ALLOWED","message":"use GET or HEAD"}}`))
			return
		}
		files.ServeHTTP(w, r)
	})
}

// noListingFS hides directories that have no index.html, so the file server
// answers 404 for them instead of listing their contents.
type noListingFS struct {
	fs http.FileSystem
}

func (n noListingFS) Open(name string) (http.File, error) {
	f, err := n.fs.Open(name)
	if err != nil {
		return nil, err
	}
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, err
	}
	if !info.IsDir() {
		return f, nil
	}
	index, err := n.fs.Open(path.Join(name, "index.html"))
	if err != nil {
		f.Close()
		return nil, os.ErrNotExist
	}
	index.Close()
	return f, nil
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
