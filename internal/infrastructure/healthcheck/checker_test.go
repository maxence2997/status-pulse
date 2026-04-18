package healthcheck

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/maxence2997/status-pulse/internal/domain/entity"
)

func TestChecker_Check_BothStagesSuccess(t *testing.T) {
	deepResp := entity.DeepHealthResponse{
		Service: "order-service",
		Version: "1.0.0",
		Status:  "healthy",
		Dependencies: []entity.DependencyStatus{
			{Name: "postgres", Type: "database", Status: "healthy"},
		},
	}
	respBody, _ := json.Marshal(deepResp)

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/health":
			w.WriteHeader(http.StatusOK)
		case "/health/pulse":
			w.Header().Set("Content-Type", "application/json")
			w.Write(respBody)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	checker := NewChecker(server.Client())
	domain := strings.TrimPrefix(server.URL, "https://")
	result := checker.Check(context.Background(), domain, time.Time{})

	if result.Error != nil {
		t.Fatalf("unexpected error: %v", result.Error)
	}
	if result.BasicStatusCode != 200 {
		t.Errorf("BasicStatusCode = %d, want 200", result.BasicStatusCode)
	}
	if result.DeepResponse == nil {
		t.Fatal("DeepResponse is nil")
	}
	if result.DeepResponse.Status != "healthy" {
		t.Errorf("DeepResponse.Status = %q, want %q", result.DeepResponse.Status, "healthy")
	}
}

func TestChecker_Check_WithSinceParam(t *testing.T) {
	var receivedSince string

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/health":
			w.WriteHeader(http.StatusOK)
		case "/health/pulse":
			receivedSince = r.URL.Query().Get("since")
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(entity.DeepHealthResponse{
				Service: "test", Version: "1.0.0", Status: "healthy",
				Dependencies: []entity.DependencyStatus{{Name: "db", Type: "database", Status: "healthy"}},
			})
		}
	}))
	defer server.Close()

	checker := NewChecker(server.Client())
	domain := strings.TrimPrefix(server.URL, "https://")
	since := time.Date(2026, 4, 18, 8, 0, 0, 0, time.UTC)
	checker.Check(context.Background(), domain, since)

	if receivedSince != "2026-04-18T08:00:00Z" {
		t.Errorf("since param = %q, want %q", receivedSince, "2026-04-18T08:00:00Z")
	}
}

func TestChecker_Check_WithoutSinceParam(t *testing.T) {
	var receivedQuery string

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/health":
			w.WriteHeader(http.StatusOK)
		case "/health/pulse":
			receivedQuery = r.URL.RawQuery
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(entity.DeepHealthResponse{
				Service: "test", Version: "1.0.0", Status: "healthy",
				Dependencies: []entity.DependencyStatus{{Name: "db", Type: "database", Status: "healthy"}},
			})
		}
	}))
	defer server.Close()

	checker := NewChecker(server.Client())
	domain := strings.TrimPrefix(server.URL, "https://")
	checker.Check(context.Background(), domain, time.Time{}) // zero = no since

	if receivedQuery != "" {
		t.Errorf("expected no query params, got %q", receivedQuery)
	}
}

func TestChecker_Check_BasicCheckFails(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()

	checker := NewChecker(server.Client())
	domain := strings.TrimPrefix(server.URL, "https://")
	result := checker.Check(context.Background(), domain, time.Time{})

	if result.BasicStatusCode != 503 {
		t.Errorf("BasicStatusCode = %d, want 503", result.BasicStatusCode)
	}
	if result.DeepResponse != nil {
		t.Error("DeepResponse should be nil when basic check fails")
	}
}

func TestChecker_Check_DeepCheckMalformed(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/health":
			w.WriteHeader(http.StatusOK)
		case "/health/pulse":
			w.Write([]byte("not json"))
		}
	}))
	defer server.Close()

	checker := NewChecker(server.Client())
	domain := strings.TrimPrefix(server.URL, "https://")
	result := checker.Check(context.Background(), domain, time.Time{})

	if result.BasicStatusCode != 200 {
		t.Errorf("BasicStatusCode = %d, want 200", result.BasicStatusCode)
	}
	if result.Error == nil {
		t.Error("expected error for malformed deep response")
	}
}

func TestChecker_Check_ConnectionRefused(t *testing.T) {
	checker := NewChecker(nil)
	result := checker.Check(context.Background(), "127.0.0.1:19999", time.Time{})

	if result.Error == nil {
		t.Error("expected error for connection refused")
	}
	if result.BasicStatusCode != 0 {
		t.Errorf("BasicStatusCode = %d, want 0", result.BasicStatusCode)
	}
}
