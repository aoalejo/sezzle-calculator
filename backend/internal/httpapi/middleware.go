package httpapi

import (
	"log"
	"net/http"
	"runtime/debug"
)

// recoverJSON answers a panic in next with a JSON 500 instead of closing the
// connection. http.ErrAbortHandler is re-panicked, as net/http expects. The
// handlers write their response once, at the end, so a panic always happens
// before anything was written.
func recoverJSON(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			v := recover()
			if v == nil {
				return
			}
			if v == http.ErrAbortHandler {
				panic(v)
			}
			log.Printf("panic serving %s %s: %v\n%s", r.Method, r.URL.Path, v, debug.Stack())
			writeError(w, newError(CodeInternalError, "internal error"))
		}()
		next.ServeHTTP(w, r)
	})
}
