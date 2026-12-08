package httpapi

import "net/http"

// NewHandler returns the HTTP handler for the whole API. Routes are registered
// without method patterns so that every error, including 405, is a JSON
// response; each handler checks the method itself.
func NewHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", handleHealth)
	mux.HandleFunc("/", handleNotFound)
	return recoverJSON(mux)
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		e := newError(CodeMethodNotAllowed, "use GET or HEAD")
		e.Allow = "GET, HEAD"
		writeError(w, e)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func handleNotFound(w http.ResponseWriter, r *http.Request) {
	writeError(w, newError(CodeNotFound, "no route for "+r.URL.Path))
}
