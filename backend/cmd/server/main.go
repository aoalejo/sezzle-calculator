// Command server runs the calculator REST API and, when STATIC_DIR is set,
// serves the built frontend from the same origin.
package main

import (
	"log"
	"net/http"
	"os"
	"path"
	"strings"
	"time"

	"github.com/aoalejo/sezzle-calculator/backend/internal/httpapi"
)

func main() {
	staticDir := envOr("STATIC_DIR", "")
	srv := &http.Server{
		Addr:              ":" + envOr("PORT", "8080"),
		Handler:           newHandler(staticDir),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
	}
	log.Printf("calculator listening on %s (static dir %q)", srv.Addr, staticDir)
	log.Fatal(srv.ListenAndServe())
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
