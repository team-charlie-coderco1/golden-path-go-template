package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEndpoints(t *testing.T) {
	handler := newHandler()

	tests := []struct {
		name   string
		path   string
		status int
		body   string
	}{
		{"Home", "/", http.StatusOK, "Hello from the Golden Path Go service!"},
		{"Health", "/healthz", http.StatusOK, "healthy"},
		{"Readiness", "/readyz", http.StatusOK, "ready"},
		{"Unknown route", "/unknown", http.StatusNotFound, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, tt.path, nil)
			response := httptest.NewRecorder()

			handler.ServeHTTP(response, request)

			if response.Code != tt.status {
				t.Errorf("expected status %d, got %d", tt.status, response.Code)
			}

			if tt.body != "" && strings.TrimSpace(response.Body.String()) != tt.body {
				t.Errorf("unexpected response body: %s", response.Body.String())
			}
		})
	}
}
