package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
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

func TestWriteErrorContentType(t *testing.T) {
	rec := httptest.NewRecorder()
	writeError(rec, newError(CodeNotFound, "not found"))

	if got := rec.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Errorf("Content-Type = %q", got)
	}
}
