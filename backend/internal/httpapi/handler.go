package httpapi

import (
	"net/http"

	"github.com/aoalejo/sezzle-calculator/backend/internal/calc"
)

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
	case "/api/v1/calculate":
		handleCalculate(w, r)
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

func handleCalculate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		e := newError(CodeMethodNotAllowed, "use POST")
		e.Allow = "POST"
		writeError(w, e)
		return
	}
	body, e := readBody(w, r)
	if e != nil {
		writeError(w, e)
		return
	}
	expr, e := decodeExpression(body)
	if e != nil {
		writeError(w, e)
		return
	}
	x, approx, err := calc.Eval(expr)
	if err != nil {
		writeError(w, fromCalc(err))
		return
	}
	s, err := calc.Format(x, approx)
	if err != nil {
		writeError(w, fromCalc(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"result": s})
}

func handleNotFound(w http.ResponseWriter, r *http.Request) {
	writeError(w, newError(CodeNotFound, "no route for "+r.URL.Path))
}
