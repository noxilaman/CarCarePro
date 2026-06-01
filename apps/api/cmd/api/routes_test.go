package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRegisterPlaceholderRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	v1 := router.Group("/api/v1")
	registerPlaceholderRoutes(v1)

	tests := map[string]string{
		"/api/v1/auth":       "auth",
		"/api/v1/users":      "user",
		"/api/v1/customers":  "customer",
		"/api/v1/vehicles":   "vehicle",
		"/api/v1/services":   "catalog",
		"/api/v1/workflows":  "workflow",
		"/api/v1/bookings":   "booking",
		"/api/v1/jobs":       "job",
		"/api/v1/qc":         "qc",
		"/api/v1/exports":    "export",
		"/api/v1/dashboard":  "dashboard",
	}

	for path, expectedModule := range tests {
		t.Run(path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, path, nil)
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("expected status 200, got %d", rec.Code)
			}

			var body map[string]string
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("failed to decode response body: %v", err)
			}

			if body["module"] != expectedModule {
				t.Fatalf("expected module %q, got %q", expectedModule, body["module"])
			}
			if body["status"] != "not_implemented" {
				t.Fatalf("expected status not_implemented, got %q", body["status"])
			}
		})
	}
}
