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
		{"keys in order b, a, op", `{"expression": {"b": 2, "a": 1, "op": "add"}}`, "(add 1 2)"},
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
		{"missing a", `{"expression": {"op": "add", "b": 2}}`, CodeInvalidExpression, `missing field "a"`},
		{"missing b", `{"expression": {"op": "add", "a": 1}}`, CodeInvalidExpression, `missing field "b"`},
		{"unknown field", `{"expression": {"op": "add", "a": 1, "b": 2, "c": 3}}`, CodeInvalidExpression, `unknown field "c"`},
		{"unknown top-level field", `{"expression": 1, "extra": 2}`, CodeInvalidExpression, `unknown field "extra"`},
		{"missing expression", `{}`, CodeInvalidExpression, `missing field "expression"`},
		{"unknown operation", `{"expression": {"op": "mod", "a": 1, "b": 2}}`, CodeUnknownOperation, `unknown operation "mod"; use add, subtract, multiply, divide, power, root or percentage`},
		{"string operand", `{"expression": {"op": "add", "a": "2", "b": 3}}`, CodeInvalidExpression, `"a" must be a number or an operation`},
		{"duplicate operand field", `{"expression": {"op": "add", "a": 1, "a": 2, "b": 3}}`, CodeInvalidExpression, `duplicate field "a"`},
		{"duplicate op field", `{"expression": {"op": "add", "op": "add", "a": 1, "b": 2}}`, CodeInvalidExpression, `duplicate field "op"`},
		{"duplicate top-level field", `{"expression": 1, "expression": 2}`, CodeInvalidExpression, `duplicate field "expression"`},
		{"uppercase op key", `{"expression": {"OP": "add", "a": 1, "b": 2}}`, CodeInvalidExpression, `unknown field "OP"`},
		{"capitalized expression key", `{"Expression": 5}`, CodeInvalidExpression, `unknown field "Expression"`},
		{"null operand", `{"expression": {"op": "add", "a": null, "b": 2}}`, CodeInvalidExpression, `"a" must be a number or an operation`},
		{"boolean operand", `{"expression": {"op": "add", "a": 1, "b": true}}`, CodeInvalidExpression, `"b" must be a number or an operation`},
		{"array operand", `{"expression": {"op": "add", "a": [1], "b": 2}}`, CodeInvalidExpression, `"a" must be a number or an operation`},
		{"null expression", `{"expression": null}`, CodeInvalidExpression, `"expression" must be a number or an operation`},
		{"top-level array", `[{"expression": 5}]`, CodeInvalidExpression, "the body must be an object"},
		{"top-level number", `5`, CodeInvalidExpression, "the body must be an object"},
		{"top-level string", `"expression"`, CodeInvalidExpression, "the body must be an object"},
		{"top-level null", `null`, CodeInvalidExpression, "the body must be an object"},
		{"op is a number", `{"expression": {"op": 5, "a": 1, "b": 2}}`, CodeInvalidExpression, `"op" must be a string`},
		{"op is null", `{"expression": {"op": null, "a": 1, "b": 2}}`, CodeInvalidExpression, `"op" must be a string`},
		{"exponent number", `{"expression": 1e5}`, CodeInvalidNumber, "exponent notation"},
		{"exponent operand", `{"expression": {"op": "add", "a": 1, "b": 2E3}}`, CodeInvalidNumber, "exponent notation"},
		{"operand out of range", `{"expression": 1` + strings.Repeat("0", 100) + `}`, CodeNumberOutOfRange, "magnitude"},
		{"unknown op before bad number", `{"expression": {"op": "mod", "a": 1e5, "b": 2}}`, CodeUnknownOperation, `unknown operation "mod"`},
		{"bad number before unknown op", `{"expression": {"a": 1e5, "op": "mod", "b": 2}}`, CodeInvalidNumber, "exponent notation"},
		{"unknown field before bad number", `{"expression": {"op": "add", "x": 1, "a": 1e5, "b": 2}}`, CodeInvalidExpression, `unknown field "x"`},
		{"trailing data", `{"expression": 5} x`, CodeInvalidJSON, "not valid JSON"},
		{"second object after the first", `{"expression": 5}{}`, CodeInvalidJSON, "not valid JSON"},
		{"whitespace-only body", " \n\t ", CodeInvalidJSON, "the body is not valid JSON"},
		{"duplicate field nested in a", `{"expression": {"op": "add", "a": {"op": "add", "a": 1, "a": 2, "b": 3}, "b": 4}}`, CodeInvalidExpression, `duplicate field "a"`},
		{"missing b before a later unknown field", `{"expression": {"op": "add", "a": 1}, "extra": 2}`, CodeInvalidExpression, `missing field "b"`},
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
	want := `"a" must be a number or an operation, for example {"expression": {"op": "add", "a": 1, "b": 2}}`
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
		{"one byte over the limit", func() *strings.Reader { return strings.NewReader(strings.Repeat(" ", maxBodyBytes+1)) }, CodeBodyTooLarge, http.StatusRequestEntityTooLarge, 0},
		{"valid JSON padded to exactly the limit", func() *strings.Reader {
			return strings.NewReader(`{"expression": 1}` + strings.Repeat(" ", maxBodyBytes-len(`{"expression": 1}`)))
		}, "", http.StatusOK, maxBodyBytes},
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

// nestedBody builds {"expression": ...} with the given number of nested operations.
func nestedBody(levels int) string {
	var b strings.Builder
	b.WriteString(`{"expression": `)
	for range levels {
		b.WriteString(`{"op": "add", "a": 1, "b": `)
	}
	b.WriteString("1")
	b.WriteString(strings.Repeat("}", levels))
	b.WriteString("}")
	return b.String()
}

func TestDecodeExpressionDepth(t *testing.T) {
	tests := []struct {
		name   string
		levels int
		code   string
	}{
		{"64 nested operations", maxDepth, ""},
		{"65 nested operations", maxDepth + 1, CodeExpressionTooDeep},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, aerr := decodeExpression([]byte(nestedBody(tt.levels)))
			if tt.code == "" {
				if aerr != nil {
					t.Fatalf("error = %s %q, want nil", aerr.Code, aerr.Message)
				}
				return
			}
			if aerr == nil || aerr.Code != tt.code {
				t.Fatalf("error = %v, want %s", aerr, tt.code)
			}
			if want := "the expression is nested deeper than 64 levels"; aerr.Message != want {
				t.Errorf("message = %q, want %q", aerr.Message, want)
			}
		})
	}
}

// nestedPath builds {"expression": ...} with one operation per letter of path:
// 'a' nests the inner operation in "a", 'b' nests it in "b". The leaf is the number 1.
func nestedPath(path string) string {
	expr := "1"
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == 'a' {
			expr = fmt.Sprintf(`{"op": "add", "a": %s, "b": 1}`, expr)
		} else {
			expr = fmt.Sprintf(`{"op": "add", "a": 1, "b": %s}`, expr)
		}
	}
	return `{"expression": ` + expr + `}`
}

func TestDecodeExpressionDepthAlongPaths(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{"65 nested operations through a", nestedPath(strings.Repeat("a", maxDepth+1))},
		{"65 nested operations through a mixed a and b path", nestedPath(strings.Repeat("ab", maxDepth/2) + "a")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, aerr := decodeExpression([]byte(tt.body))
			if aerr == nil || aerr.Code != CodeExpressionTooDeep {
				t.Fatalf("error = %v, want %s", aerr, CodeExpressionTooDeep)
			}
		})
	}
}
