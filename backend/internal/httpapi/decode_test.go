package httpapi

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aoalejo/sezzle-calculator/backend/internal/calc"
)

// describe renders a decoded expression as a prefix tree so tests can compare structure.
func describe(e calc.Expr) string {
	switch v := e.(type) {
	case calc.Number:
		return v.Value.RatString()
	case calc.Operation:
		return fmt.Sprintf("(%s %s %s)", v.Op, describe(v.A), describe(v.B))
	}
	return fmt.Sprintf("%T", e)
}

func TestDecodeExpressionValid(t *testing.T) {
	tests := []struct {
		name string
		body string
		want string
	}{
		{"lone number", `{"expression": 5}`, "5"},
		{"negative fraction", `{"expression": -0.25}`, "-1/4"},
		{"single operation", `{"expression": {"op": "add", "a": 1, "b": 2}}`, "(add 1 2)"},
		{"one plus two times five", `{"expression": {"op": "add", "a": 1, "b": {"op": "multiply", "a": 2, "b": 5}}}`, "(add 1 (multiply 2 5))"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			expr, aerr := decodeExpression([]byte(tt.body))
			if aerr != nil {
				t.Fatalf("decodeExpression(%s) error = %s %q, want nil", tt.body, aerr.Code, aerr.Message)
			}
			if got := describe(expr); got != tt.want {
				t.Errorf("decodeExpression(%s) = %s, want %s", tt.body, got, tt.want)
			}
		})
	}
}

func TestDecodeExpressionErrors(t *testing.T) {
	tests := []struct {
		name string
		body string
		code string
		msg  string
	}{
		{"broken JSON", `{"expression": 5`, CodeInvalidJSON, "the body is not valid JSON"},
		{"empty object", `{"expression": {}}`, CodeInvalidExpression, `missing field "op"`},
		{"missing b", `{"expression": {"op": "add", "a": 1}}`, CodeInvalidExpression, `missing field "b"`},
		{"unknown field", `{"expression": {"op": "add", "a": 1, "b": 2, "c": 3}}`, CodeInvalidExpression, `unknown field "c"`},
		{"unknown top-level field", `{"expression": 1, "extra": 2}`, CodeInvalidExpression, `unknown field "extra"`},
		{"missing expression", `{}`, CodeInvalidExpression, `missing field "expression"`},
		{"unknown operation", `{"expression": {"op": "mod", "a": 1, "b": 2}}`, CodeUnknownOperation, `unknown operation "mod"; use add, subtract, multiply or divide`},
		{"string operand", `{"expression": {"op": "add", "a": "2", "b": 3}}`, CodeInvalidExpression, "a must be a number or an operation"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			expr, aerr := decodeExpression([]byte(tt.body))
			if aerr == nil {
				t.Fatalf("decodeExpression(%s) = %s, want error %s", tt.body, describe(expr), tt.code)
			}
			if aerr.Code != tt.code {
				t.Errorf("code = %s, want %s (message %q)", aerr.Code, tt.code, aerr.Message)
			}
			if !strings.Contains(aerr.Message, tt.msg) {
				t.Errorf("message = %q, want it to contain %q", aerr.Message, tt.msg)
			}
		})
	}
}

func TestStringOperandMessage(t *testing.T) {
	_, aerr := decodeExpression([]byte(`{"expression": {"op": "add", "a": "2", "b": 3}}`))
	if aerr == nil {
		t.Fatal("decodeExpression with a string operand returned no error")
	}
	want := `a must be a number or an operation, for example {"expression": {"op": "add", "a": 1, "b": 2}}`
	if aerr.Message != want {
		t.Errorf("message = %q, want %q", aerr.Message, want)
	}
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, errors.New("connection reset") }

func TestReadBody(t *testing.T) {
	tests := []struct {
		name    string
		reader  func() *strings.Reader
		code    string
		status  int
		wantLen int
	}{
		{"within the limit", func() *strings.Reader { return strings.NewReader(`{"expression": 1}`) }, "", http.StatusOK, len(`{"expression": 1}`)},
		{"exactly the limit", func() *strings.Reader { return strings.NewReader(strings.Repeat(" ", maxBodyBytes)) }, "", http.StatusOK, maxBodyBytes},
		{"empty body", func() *strings.Reader { return strings.NewReader("") }, CodeInvalidJSON, http.StatusBadRequest, 0},
		{"17 KB body", func() *strings.Reader { return strings.NewReader(strings.Repeat("a", 17*1024)) }, CodeBodyTooLarge, http.StatusRequestEntityTooLarge, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/calculate", tt.reader())
			rec := httptest.NewRecorder()
			body, aerr := readBody(rec, req)
			if tt.code == "" {
				if aerr != nil {
					t.Fatalf("readBody error = %s %q, want nil", aerr.Code, aerr.Message)
				}
				if len(body) != tt.wantLen {
					t.Errorf("readBody length = %d, want %d", len(body), tt.wantLen)
				}
				return
			}
			if aerr == nil {
				t.Fatalf("readBody returned %d bytes, want error %s", len(body), tt.code)
			}
			if aerr.Code != tt.code || aerr.Status != tt.status {
				t.Errorf("error = %s %d, want %s %d", aerr.Code, aerr.Status, tt.code, tt.status)
			}
		})
	}
}

func TestReadBodyTooLargeMessage(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(strings.Repeat("a", 17*1024)))
	_, aerr := readBody(httptest.NewRecorder(), req)
	if aerr == nil {
		t.Fatal("readBody returned no error for a 17 KB body")
	}
	if want := "the body must be at most 16384 bytes"; aerr.Message != want {
		t.Errorf("message = %q, want %q", aerr.Message, want)
	}
}

func TestReadBodyReadError(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", failingReader{})
	body, aerr := readBody(httptest.NewRecorder(), req)
	if aerr == nil || aerr.Code != CodeInvalidJSON {
		t.Fatalf("readBody error = %v, want %s", aerr, CodeInvalidJSON)
	}
	if body != nil {
		t.Errorf("readBody body = %q, want nil on error", body)
	}
}
