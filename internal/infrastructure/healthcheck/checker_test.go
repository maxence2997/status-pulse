package healthcheck

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/maxence-charriere/status-pulse/internal/domain/entity"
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
	result := checker.Check(context.Background(), domain)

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
	if len(result.DeepResponse.Dependencies) != 1 {
		t.Errorf("Dependencies length = %d, want 1", len(result.DeepResponse.Dependencies))
	}
}

func TestChecker_Check_BasicCheckFails(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()

	checker := NewChecker(server.Client())
	domain := strings.TrimPrefix(server.URL, "https://")
	result := checker.Check(context.Background(), domain)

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
	result := checker.Check(context.Background(), domain)

	if result.BasicStatusCode != 200 {
		t.Errorf("BasicStatusCode = %d, want 200", result.BasicStatusCode)
	}
	if result.Error == nil {
		t.Error("expected error for malformed deep response")
	}
	if result.DeepResponse != nil {
		t.Error("DeepResponse should be nil for malformed response")
	}
}

func TestChecker_Check_ConnectionRefused(t *testing.T) {
	checker := NewChecker(nil)
	result := checker.Check(context.Background(), "127.0.0.1:19999")

	if result.Error == nil {
		t.Error("expected error for connection refused")
	}
	if result.BasicStatusCode != 0 {
		t.Errorf("BasicStatusCode = %d, want 0", result.BasicStatusCode)
	}
}
