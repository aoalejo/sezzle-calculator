package httpapi

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/aoalejo/sezzle-calculator/backend/internal/calc"
)

func TestStatusForCodes(t *testing.T) {
	tests := []struct {
		code   string
		status int
	}{
		{CodeInvalidJSON, http.StatusBadRequest},
		{CodeInvalidExpression, http.StatusBadRequest},
		{CodeUnknownOperation, http.StatusBadRequest},
		{CodeInvalidNumber, http.StatusBadRequest},
		{CodeNumberOutOfRange, http.StatusBadRequest},
		{CodeExpressionTooDeep, http.StatusBadRequest},
		{CodeDivisionByZero, http.StatusUnprocessableEntity},
		{CodeResultOutOfRange, http.StatusUnprocessableEntity},
		{CodeNoRealResult, http.StatusUnprocessableEntity},
		{CodeInvalidRootDegree, http.StatusUnprocessableEntity},
		{CodeNotFound, http.StatusNotFound},
		{CodeMethodNotAllowed, http.StatusMethodNotAllowed},
		{CodeBodyTooLarge, http.StatusRequestEntityTooLarge},
		{CodeInternalError, http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.code, func(t *testing.T) {
			if got := statusFor(tt.code); got != tt.status {
				t.Errorf("statusFor(%q) = %d, want %d", tt.code, got, tt.status)
			}
			if got := newError(tt.code, "msg").Status; got != tt.status {
				t.Errorf("newError(%q).Status = %d, want %d", tt.code, got, tt.status)
			}
		})
	}
}

func TestStatusForUnknownCode(t *testing.T) {
	if got := statusFor("NO_SUCH_CODE"); got != http.StatusInternalServerError {
		t.Errorf("statusFor(unknown) = %d, want 500", got)
	}
}

func TestWriteErrorBody(t *testing.T) {
	rec := httptest.NewRecorder()
	writeError(rec, newError(CodeDivisionByZero, "divide: division by zero"))

	if rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("status = %d, want 422", rec.Code)
	}
	want := `{"error":{"code":"DIVISION_BY_ZERO","message":"divide: division by zero"}}`
	if got := rec.Body.String(); got != want {
		t.Errorf("body = %s\nwant %s", got, want)
	}
}

func TestWriteJSONHeaders(t *testing.T) {
	rec := httptest.NewRecorder()
	writeJSON(rec, http.StatusOK, map[string]string{"status": "ok"})

	if got := rec.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Errorf("Content-Type = %q", got)
	}
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
	if got := rec.Body.String(); got != `{"status":"ok"}` {
		t.Errorf("body = %s, want no trailing newline", got)
	}
}

func TestWriteErrorAllowHeader(t *testing.T) {
	rec := httptest.NewRecorder()
	e := newError(CodeMethodNotAllowed, "use POST")
	e.Allow = "POST"
	writeError(rec, e)

	if got := rec.Header().Get("Allow"); got != "POST" {
		t.Errorf("Allow = %q, want POST", got)
	}
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want 405", rec.Code)
	}
}

func TestWriteJSONEncodingFailure(t *testing.T) {
	rec := httptest.NewRecorder()
	writeJSON(rec, http.StatusOK, func() {})

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
	if got := rec.Body.String(); got != internalErrorBody {
		t.Errorf("body = %s, want %s", got, internalErrorBody)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Errorf("Content-Type = %q", got)
	}
}

func TestFromCalc(t *testing.T) {
	tests := []struct {
		name    string
		err     error
		code    string
		message string
	}{
		{"invalid number", &calc.Error{Kind: calc.InvalidNumber, Msg: "bad"}, CodeInvalidNumber, "bad"},
		{"number out of range", &calc.Error{Kind: calc.NumberOutOfRange, Msg: "big"}, CodeNumberOutOfRange, "big"},
		{"division by zero", &calc.Error{Kind: calc.DivisionByZero, Op: calc.Divide, Msg: "division by zero"}, CodeDivisionByZero, "divide: division by zero"},
		{"result out of range", fmt.Errorf("wrapped: %w", &calc.Error{Kind: calc.ResultOutOfRange, Op: calc.Multiply, Msg: "result out of range"}), CodeResultOutOfRange, "multiply: result out of range"},
		{"no real result", &calc.Error{Kind: calc.NoRealResult, Op: calc.Root, Msg: "no real result"}, CodeNoRealResult, "root: no real result"},
		{"invalid root degree", &calc.Error{Kind: calc.InvalidRootDegree, Op: calc.Root, Msg: "bad degree"}, CodeInvalidRootDegree, "root: bad degree"},
		{"unknown kind", &calc.Error{Msg: "?"}, CodeInternalError, "internal error"},
		{"not a calc error", errors.New("boom"), CodeInternalError, "internal error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := fromCalc(tt.err)
			if got.Code != tt.code || got.Message != tt.message || got.Status != statusFor(tt.code) {
				t.Errorf("fromCalc = %+v, want code %s, message %q", got, tt.code, tt.message)
			}
		})
	}
}

func TestWriteErrorContentType(t *testing.T) {
	rec := httptest.NewRecorder()
	writeError(rec, newError(CodeNotFound, "not found"))

	if got := rec.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Errorf("Content-Type = %q", got)
	}
}
