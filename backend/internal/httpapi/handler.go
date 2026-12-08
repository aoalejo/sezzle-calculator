package httpapi

import "net/http"

// NewHandler returns the HTTP handler for the whole API. It dispatches on the
// exact path instead of using http.ServeMux, because ServeMux answers unclean
// paths such as "//api/health" or "/api/../x" with an HTML redirect, and every
// response of this API must be JSON. Each route checks the method itself.
func NewHandler() http.Handler {
	return recoverJSON(http.HandlerFunc(route))
}

func route(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/api/health":
		handleHealth(w, r)
	default:
		handleNotFound(w, r)
	}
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
