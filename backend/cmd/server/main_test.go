package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/aoalejo/sezzle-calculator/backend/internal/httpapi"
)

func TestEnvOrFallsBackWhenUnset(t *testing.T) {
	const key = "CALC_TEST_PORT_UNSET"
	if got := envOr(key, "8080"); got != "8080" {
		t.Errorf("envOr(unset) = %q, want %q", got, "8080")
	}
}

func TestEnvOrFallsBackWhenEmpty(t *testing.T) {
	const key = "CALC_TEST_PORT_EMPTY"
	t.Setenv(key, "")
	if got := envOr(key, "8080"); got != "8080" {
		t.Errorf("envOr(empty) = %q, want %q", got, "8080")
	}
}

func TestEnvOrUsesValueWhenSet(t *testing.T) {
	const key = "CALC_TEST_PORT_SET"
	t.Setenv(key, "9090")
	if got := envOr(key, "8080"); got != "9090" {
		t.Errorf("envOr(set) = %q, want %q", got, "9090")
	}
}

func TestHealthThroughHandler(t *testing.T) {
	rec := httptest.NewRecorder()
	httpapi.NewHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Body.String(); got != `{"status":"ok"}` {
		t.Errorf("body = %q, want %q", got, `{"status":"ok"}`)
	}
}
