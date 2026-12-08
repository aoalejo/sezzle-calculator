package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// INTERNAL_ERROR is not in this table: no input reaches it on purpose. It is
// covered by TestRecoverJSONAnswersPanicAsJSON in middleware_test.go.
func TestErrorCatalogOverHTTP(t *testing.T) {
	deep := "1"
	for i := 0; i < 65; i++ {
		deep = fmt.Sprintf(`{"op": "add", "a": %s, "b": 1}`, deep)
	}
	tests := []struct {
		name   string
		method string
		path   string
		body   string
		status int
		code   string
	}{
		{"broken JSON", http.MethodPost, "/api/v1/calculate", `{"expression": `, http.StatusBadRequest, "INVALID_JSON"},
		{"trailing data", http.MethodPost, "/api/v1/calculate", `{"expression": {"op": "add", "a": 1, "b": 2}} x`, http.StatusBadRequest, "INVALID_JSON"},
		{"empty body", http.MethodPost, "/api/v1/calculate", ``, http.StatusBadRequest, "INVALID_JSON"},
		{"string operand", http.MethodPost, "/api/v1/calculate", `{"expression": {"op": "add", "a": "2", "b": 3}}`, http.StatusBadRequest, "INVALID_EXPRESSION"},
		{"unknown field", http.MethodPost, "/api/v1/calculate", `{"expression": {"op": "add", "a": 1, "b": 2, "c": 3}}`, http.StatusBadRequest, "INVALID_EXPRESSION"},
		{"null expression", http.MethodPost, "/api/v1/calculate", `{"expression": null}`, http.StatusBadRequest, "INVALID_EXPRESSION"},
		{"unknown operation", http.MethodPost, "/api/v1/calculate", `{"expression": {"op": "mod", "a": 2, "b": 3}}`, http.StatusBadRequest, "UNKNOWN_OPERATION"},
		{"exponent notation", http.MethodPost, "/api/v1/calculate", `{"expression": {"op": "add", "a": 1e5, "b": 1}}`, http.StatusBadRequest, "INVALID_NUMBER"},
		{"operand out of range", http.MethodPost, "/api/v1/calculate", `{"expression": {"op": "add", "a": ` + strings.Repeat("1", 101) + `, "b": 1}}`, http.StatusBadRequest, "NUMBER_OUT_OF_RANGE"},
		{"expression too deep", http.MethodPost, "/api/v1/calculate", `{"expression": ` + deep + `}`, http.StatusBadRequest, "EXPRESSION_TOO_DEEP"},
		{"division by zero", http.MethodPost, "/api/v1/calculate", `{"expression": {"op": "divide", "a": 1, "b": 0}}`, http.StatusUnprocessableEntity, "DIVISION_BY_ZERO"},
		{"result out of range", http.MethodPost, "/api/v1/calculate", `{"expression": {"op": "multiply", "a": ` + "1" + strings.Repeat("0", 60) + `, "b": ` + "1" + strings.Repeat("0", 60) + `}}`, http.StatusUnprocessableEntity, "RESULT_OUT_OF_RANGE"},
		{"no real result", http.MethodPost, "/api/v1/calculate", `{"expression": {"op": "root", "a": 2, "b": -4}}`, http.StatusUnprocessableEntity, "NO_REAL_RESULT"},
		{"no real power", http.MethodPost, "/api/v1/calculate", `{"expression": {"op": "power", "a": -8, "b": 0.5}}`, http.StatusUnprocessableEntity, "NO_REAL_RESULT"},
		{"invalid root degree", http.MethodPost, "/api/v1/calculate", `{"expression": {"op": "root", "a": 2.5, "b": 8}}`, http.StatusUnprocessableEntity, "INVALID_ROOT_DEGREE"},
		{"zero to a negative power", http.MethodPost, "/api/v1/calculate", `{"expression": {"op": "power", "a": 0, "b": -1}}`, http.StatusUnprocessableEntity, "DIVISION_BY_ZERO"},
		{"power out of range", http.MethodPost, "/api/v1/calculate", `{"expression": {"op": "power", "a": 10, "b": 200}}`, http.StatusUnprocessableEntity, "RESULT_OUT_OF_RANGE"},
		{"power is a known operation", http.MethodPost, "/api/v1/calculate", `{"expression": {"op": "power"}}`, http.StatusBadRequest, "INVALID_EXPRESSION"},
		{"unknown path", http.MethodGet, "/api/v1/nope", ``, http.StatusNotFound, "NOT_FOUND"},
		{"wrong method", http.MethodGet, "/api/v1/calculate", ``, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED"},
		{"body too large", http.MethodPost, "/api/v1/calculate", `{"expression": {"op": "add", "a": 1, "b": 2}, "pad": "` + strings.Repeat("x", 17*1024) + `"}`, http.StatusRequestEntityTooLarge, "BODY_TOO_LARGE"},
		{"validate before evaluate", http.MethodPost, "/api/v1/calculate", `{"expression":{"op":"add","a":{"op":"divide","a":1,"b":0},"b":{"op":"mod","a":1,"b":2}}}`, http.StatusBadRequest, "UNKNOWN_OPERATION"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			NewHandler().ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body)))
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d (body %s)", rec.Code, tt.status, rec.Body)
			}
			if got := rec.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
				t.Errorf("Content-Type = %q", got)
			}
			if tt.status == http.StatusMethodNotAllowed && rec.Header().Get("Allow") != "POST" {
				t.Errorf("Allow = %q, want POST", rec.Header().Get("Allow"))
			}
			var body errorBody
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("body is not the error envelope: %v (body %s)", err, rec.Body)
			}
			if body.Error.Code != tt.code {
				t.Errorf("code = %q, want %q", body.Error.Code, tt.code)
			}
			if body.Error.Message == "" {
				t.Errorf("message is empty")
			}
		})
	}
}
