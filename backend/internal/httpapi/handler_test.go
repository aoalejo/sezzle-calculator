package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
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

func servePost(t *testing.T, body string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	NewHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/calculate", strings.NewReader(body)))
	return rec
}

func TestCalculateSuccess(t *testing.T) {
	tests := []struct {
		name string
		body string
		want string
	}{
		{"addition", `{"expression": {"op": "add", "a": 2, "b": 3}}`, `{"result":"5"}`},
		{"nested", `{"expression": {"op": "add", "a": 1, "b": {"op": "multiply", "a": 2, "b": 5}}}`, `{"result":"11"}`},
		{"decimal sum", `{"expression": {"op": "add", "a": 0.1, "b": 0.2}}`, `{"result":"0.3"}`},
		{"percentage", `{"expression": {"op": "percentage", "a": 15, "b": 200}}`, `{"result":"30"}`},
		{"exact power", `{"expression": {"op": "power", "a": 2, "b": 10}}`, `{"result":"1024"}`},
		{"negative power", `{"expression": {"op": "power", "a": 2, "b": -2}}`, `{"result":"0.25"}`},
		{"approximate power", `{"expression": {"op": "power", "a": 2, "b": 0.5}}`, `{"result":"1.414213562"}`},
		{"exact root", `{"expression": {"op": "root", "a": 2, "b": 16}}`, `{"result":"4"}`},
		{"approximate root", `{"expression": {"op": "root", "a": 2, "b": 2}}`, `{"result":"1.414213562"}`},
		{"odd root of a negative", `{"expression": {"op": "root", "a": 3, "b": -8}}`, `{"result":"-2"}`},
		{"rounded quotient", `{"expression": {"op": "divide", "a": 1, "b": 3}}`, `{"result":"0.3333333333"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := servePost(t, tt.body)
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body)
			}
			if got := rec.Body.String(); got != tt.want {
				t.Errorf("body = %s, want %s", got, tt.want)
			}
			if got := rec.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
				t.Errorf("Content-Type = %q", got)
			}
		})
	}
}

func TestCalculateDivisionByZero(t *testing.T) {
	rec := servePost(t, `{"expression": {"op": "divide", "a": 5, "b": 0}}`)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422", rec.Code)
	}
	var body errorBody
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("body is not JSON: %v", err)
	}
	if body.Error.Code != CodeDivisionByZero {
		t.Errorf("code = %q, want %q", body.Error.Code, CodeDivisionByZero)
	}
	if body.Error.Message != "divide: division by zero" {
		t.Errorf("message = %q", body.Error.Message)
	}
}

func TestCalculateRejectsGET(t *testing.T) {
	rec := serve(t, http.MethodGet, "/api/v1/calculate")
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", rec.Code)
	}
	if got := rec.Header().Get("Allow"); got != "POST" {
		t.Errorf("Allow = %q, want POST", got)
	}
	var body errorBody
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("body is not JSON: %v", err)
	}
	if body.Error.Code != CodeMethodNotAllowed {
		t.Errorf("code = %q, want %q", body.Error.Code, CodeMethodNotAllowed)
	}
}

func TestCalculateWithoutContentTypeHeader(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/calculate", strings.NewReader(`{"expression": {"op": "add", "a": 2, "b": 3}}`))
	req.Header.Del("Content-Type")
	rec := httptest.NewRecorder()
	NewHandler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Body.String() != `{"result":"5"}` {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body)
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
