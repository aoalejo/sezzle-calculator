package httpapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/aoalejo/sezzle-calculator/backend/internal/calc"
)

// The frontend keypad stays well under both limits: frontend/src/calculator/keypad.ts
// caps numbers at 10 digits and expressions at 32 operators.
const (
	maxBodyBytes = 16 << 10
	maxDepth     = 64
	example      = `{"expression": {"op": "add", "a": 1, "b": 2}}`
)

// readBody reads the whole request body, refusing bodies above maxBodyBytes.
func readBody(w http.ResponseWriter, r *http.Request) ([]byte, *apiError) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	var tooLarge *http.MaxBytesError
	switch {
	case errors.As(err, &tooLarge):
		return nil, newError(CodeBodyTooLarge, fmt.Sprintf("the body must be at most %d bytes", maxBodyBytes))
	case err != nil:
		return nil, newError(CodeInvalidJSON, "the body could not be read")
	case len(body) == 0:
		return nil, newError(CodeInvalidJSON, "the body is empty")
	}
	return body, nil
}

// decodeExpression turns a request body into a calc expression. The body is
// validated as JSON first, then walked token by token, so the first problem in
// document order is the one reported.
func decodeExpression(body []byte) (calc.Expr, *apiError) {
	if !json.Valid(body) {
		return nil, newError(CodeInvalidJSON, "the body is not valid JSON")
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	w := walker{dec: dec}

	tok, aerr := w.token()
	if aerr != nil {
		return nil, aerr
	}
	if tok != json.Delim('{') {
		return nil, invalidExpression(`the body must be an object with the field "expression"`)
	}
	var expr calc.Expr
	seen := map[string]bool{}
	for dec.More() {
		key, aerr := w.key()
		if aerr != nil {
			return nil, aerr
		}
		if key != "expression" {
			return nil, invalidExpression(fmt.Sprintf("unknown field %q", key))
		}
		if seen[key] {
			return nil, invalidExpression(fmt.Sprintf("duplicate field %q", key))
		}
		seen[key] = true
		if expr, aerr = w.expression("expression", 1); aerr != nil {
			return nil, aerr
		}
	}
	if expr == nil {
		return nil, invalidExpression(`missing field "expression"`)
	}
	return expr, nil
}

// walker reads the tokens of a body that is already known to be valid JSON.
type walker struct {
	dec *json.Decoder
}

// token is the single place where a Token error is turned into an apiError. It
// is unreachable after json.Valid and only keeps the walk panic-free.
func (w walker) token() (json.Token, *apiError) {
	tok, err := w.dec.Token()
	if err != nil {
		return nil, newError(CodeInvalidJSON, "the body is not valid JSON")
	}
	return tok, nil
}

func (w walker) key() (string, *apiError) {
	tok, aerr := w.token()
	if aerr != nil {
		return "", aerr
	}
	// Object keys are always strings in valid JSON, so this assertion cannot fail.
	key, _ := tok.(string)
	return key, nil
}

// expression reads the value at a position where an expression is expected.
// name is the field it sits in, for the error message, and level is the depth
// an operation found here would have (the top operation is level 1).
func (w walker) expression(name string, level int) (calc.Expr, *apiError) {
	tok, aerr := w.token()
	if aerr != nil {
		return nil, aerr
	}
	switch t := tok.(type) {
	case json.Number:
		x, err := calc.ParseNumber(string(t))
		if err != nil {
			return nil, fromCalc(err)
		}
		return calc.Number{Value: x}, nil
	case json.Delim:
		if t == '{' {
			return w.operation(level)
		}
	}
	return nil, invalidExpression(fmt.Sprintf("%q must be a number or an operation", name))
}

// operation reads the fields of an operation object whose opening brace is already consumed.
func (w walker) operation(level int) (calc.Expr, *apiError) {
	if level > maxDepth {
		return nil, newError(CodeExpressionTooDeep, fmt.Sprintf("the expression is nested deeper than %d levels", maxDepth))
	}
	var (
		op   calc.Op
		a, b calc.Expr
		seen = map[string]bool{}
	)
	for w.dec.More() {
		key, aerr := w.key()
		if aerr != nil {
			return nil, aerr
		}
		if seen[key] {
			return nil, invalidExpression(fmt.Sprintf("duplicate field %q", key))
		}
		seen[key] = true
		switch key {
		case "op":
			op, aerr = w.opName()
		case "a":
			a, aerr = w.expression("a", level+1)
		case "b":
			b, aerr = w.expression("b", level+1)
		default:
			return nil, invalidExpression(fmt.Sprintf("unknown field %q", key))
		}
		if aerr != nil {
			return nil, aerr
		}
	}
	// Consume the closing brace; its error is unreachable after json.Valid.
	_, _ = w.token()
	switch {
	case op == "":
		return nil, invalidExpression(`missing field "op"`)
	case a == nil:
		return nil, invalidExpression(`missing field "a"`)
	case b == nil:
		return nil, invalidExpression(`missing field "b"`)
	}
	return calc.Operation{Op: op, A: a, B: b}, nil
}

// opName reads the value of an "op" field and checks that it names an operation.
func (w walker) opName() (calc.Op, *apiError) {
	tok, aerr := w.token()
	if aerr != nil {
		return "", aerr
	}
	name, ok := tok.(string)
	if !ok {
		return "", invalidExpression(fmt.Sprintf("%q must be a string", "op"))
	}
	op, ok := calc.ParseOp(name)
	if !ok {
		return "", newError(CodeUnknownOperation, fmt.Sprintf("unknown operation %q; use add, subtract, multiply, divide, power, root or percentage", name))
	}
	return op, nil
}

// invalidExpression builds an INVALID_EXPRESSION error whose message ends with a valid example.
func invalidExpression(msg string) *apiError {
	return newError(CodeInvalidExpression, msg+", for example "+example)
}
