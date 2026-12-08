package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func serve(t *testing.T, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	NewHandler().ServeHTTP(rec, httptest.NewRequest(method, path, nil))
	return rec
}

func TestHealthGET(t *testing.T) {
	rec := serve(t, http.MethodGet, "/api/health")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Errorf("Content-Type = %q, want JSON", got)
	}
	if got := rec.Body.String(); got != `{"status":"ok"}` {
		t.Errorf("body = %q, want %q", got, `{"status":"ok"}`)
	}
}

func TestHealthHEAD(t *testing.T) {
	rec := serve(t, http.MethodHead, "/api/health")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestHealthRejectsOtherMethods(t *testing.T) {
	rec := serve(t, http.MethodPut, "/api/health")
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
	if got := rec.Header().Get("Allow"); got != "GET, HEAD" {
		t.Errorf("Allow = %q, want %q", got, "GET, HEAD")
	}
	var body errorBody
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("body is not JSON: %v", err)
	}
	if body.Error.Code != CodeMethodNotAllowed {
		t.Errorf("code = %q, want %q", body.Error.Code, CodeMethodNotAllowed)
	}
}

func TestUncleanPathsAreJSON404WithoutRedirect(t *testing.T) {
	for _, target := range []string{"http://example.com//api/health", "http://example.com/api/../x", "http://example.com/api/health/"} {
		t.Run(target, func(t *testing.T) {
			rec := httptest.NewRecorder()
			NewHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
			if rec.Code != http.StatusNotFound {
				t.Fatalf("status = %d, want 404 (Location %q)", rec.Code, rec.Header().Get("Location"))
			}
			if got := rec.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
				t.Errorf("Content-Type = %q", got)
			}
		})
	}
}

func TestUnknownPathsAreJSON404(t *testing.T) {
	for _, path := range []string{"/api", "/api/nope", "/foo", "/"} {
		t.Run(path, func(t *testing.T) {
			rec := serve(t, http.MethodGet, path)
			if rec.Code != http.StatusNotFound {
				t.Fatalf("status = %d, want %d (no redirect)", rec.Code, http.StatusNotFound)
			}
			var body errorBody
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("body is not JSON: %v", err)
			}
			if body.Error.Code != CodeNotFound {
				t.Errorf("code = %q, want %q", body.Error.Code, CodeNotFound)
			}
		})
	}
}
