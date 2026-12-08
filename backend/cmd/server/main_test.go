package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// Smoke test that proves the toolchain works. Replace once real handlers exist.
func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	newMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
}
