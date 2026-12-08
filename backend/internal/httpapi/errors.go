package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/aoalejo/sezzle-calculator/backend/internal/calc"
)

// Error codes from the catalog in specs/001-full-stack-calculator/contracts/http-api.md.
const (
	CodeInvalidJSON       = "INVALID_JSON"
	CodeInvalidExpression = "INVALID_EXPRESSION"
	CodeUnknownOperation  = "UNKNOWN_OPERATION"
	CodeInvalidNumber     = "INVALID_NUMBER"
	CodeNumberOutOfRange  = "NUMBER_OUT_OF_RANGE"
	CodeExpressionTooDeep = "EXPRESSION_TOO_DEEP"
	CodeDivisionByZero    = "DIVISION_BY_ZERO"
	CodeResultOutOfRange  = "RESULT_OUT_OF_RANGE"
	CodeNoRealResult      = "NO_REAL_RESULT"
	CodeInvalidRootDegree = "INVALID_ROOT_DEGREE"
	CodeNotFound          = "NOT_FOUND"
	CodeMethodNotAllowed  = "METHOD_NOT_ALLOWED"
	CodeBodyTooLarge      = "BODY_TOO_LARGE"
	CodeInternalError     = "INTERNAL_ERROR"
)

// statuses maps each catalog code to its HTTP status.
var statuses = map[string]int{
	CodeInvalidJSON:       http.StatusBadRequest,
	CodeInvalidExpression: http.StatusBadRequest,
	CodeUnknownOperation:  http.StatusBadRequest,
	CodeInvalidNumber:     http.StatusBadRequest,
	CodeNumberOutOfRange:  http.StatusBadRequest,
	CodeExpressionTooDeep: http.StatusBadRequest,
	CodeDivisionByZero:    http.StatusUnprocessableEntity,
	CodeResultOutOfRange:  http.StatusUnprocessableEntity,
	CodeNoRealResult:      http.StatusUnprocessableEntity,
	CodeInvalidRootDegree: http.StatusUnprocessableEntity,
	CodeNotFound:          http.StatusNotFound,
	CodeMethodNotAllowed:  http.StatusMethodNotAllowed,
	CodeBodyTooLarge:      http.StatusRequestEntityTooLarge,
	CodeInternalError:     http.StatusInternalServerError,
}

// apiError is an error response ready to be written to the client. Allow,
// when set, is sent as the Allow header (405 responses).
type apiError struct {
	Status  int
	Code    string
	Message string
	Allow   string
}

// errorBody is the JSON envelope for every error response.
type errorBody struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// statusFor returns the HTTP status for a catalog code, or 500 for an unknown code.
func statusFor(code string) int {
	if status, ok := statuses[code]; ok {
		return status
	}
	return http.StatusInternalServerError
}

func newError(code, message string) *apiError {
	return &apiError{Status: statusFor(code), Code: code, Message: message}
}

// fromCalc converts an error from the calc package into the API error to send.
// Anything that is not a *calc.Error becomes an internal error without details.
func fromCalc(err error) *apiError {
	var ce *calc.Error
	if errors.As(err, &ce) {
		switch ce.Kind {
		case calc.InvalidNumber:
			return newError(CodeInvalidNumber, ce.Error())
		case calc.NumberOutOfRange:
			return newError(CodeNumberOutOfRange, ce.Error())
		case calc.DivisionByZero:
			return newError(CodeDivisionByZero, ce.Error())
		case calc.ResultOutOfRange:
			return newError(CodeResultOutOfRange, ce.Error())
		case calc.NoRealResult:
			return newError(CodeNoRealResult, ce.Error())
		case calc.InvalidRootDegree:
			return newError(CodeInvalidRootDegree, ce.Error())
		}
	}
	return newError(CodeInternalError, "internal error")
}

// internalErrorBody is sent when a response cannot be encoded, so that even
// that failure is a JSON error.
const internalErrorBody = `{"error":{"code":"INTERNAL_ERROR","message":"internal error"}}`

// writeJSON writes v as a JSON body with the given status.
func writeJSON(w http.ResponseWriter, status int, v any) {
	data, err := json.Marshal(v)
	if err != nil {
		status, data = http.StatusInternalServerError, []byte(internalErrorBody)
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(data)
}

// writeError writes e as the standard error envelope, with its Allow header if any.
func writeError(w http.ResponseWriter, e *apiError) {
	if e.Allow != "" {
		w.Header().Set("Allow", e.Allow)
	}
	writeJSON(w, e.Status, errorBody{Error: errorDetail{Code: e.Code, Message: e.Message}})
}
