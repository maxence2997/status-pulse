package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/maxence2997/status-pulse/internal/domain/entity"
	"github.com/maxence2997/status-pulse/internal/domain/port"
)

func init() {
	gin.SetMode(gin.TestMode)
}

// ── Mock health checker ─────────────────────────────────────────────────────

type stubHealthChecker struct {
	result port.HealthCheckResult
}

func (s *stubHealthChecker) Check(_ context.Context, _ string, _ time.Time) port.HealthCheckResult {
	return s.result
}

// ── Helper ──────────────────────────────────────────────────────────────────

func doCheck(t *testing.T, checker port.HealthChecker, body string) *httptest.ResponseRecorder {
	t.Helper()
	h := &ServiceHandler{
		healthChecker: checker,
		logger:        zap.NewNop(),
	}

	w := httptest.NewRecorder()
	c, r := gin.CreateTestContext(w)
	r.POST("/check", h.Check)

	c.Request = httptest.NewRequest(http.MethodPost, "/check", bytes.NewBufferString(body))
	c.Request.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, c.Request)
	return w
}

func parseCheckResponse(t *testing.T, w *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var resp map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v (body: %s)", err, w.Body.String())
	}
	return resp
}

// ── Tests ───────────────────────────────────────────────────────────────────

func TestCheck_SuccessfulCheck(t *testing.T) {
	checker := &stubHealthChecker{result: port.HealthCheckResult{
		BasicStatusCode: 200,
		DeepResponse: &entity.DeepHealthResponse{
			Service: "my-service",
			Version: "1.0.0",
			Status:  "healthy",
			Dependencies: []entity.DependencyStatus{
				{Name: "db", Type: "database", Status: "healthy"},
			},
		},
	}}

	w := doCheck(t, checker, `{"hostname":"svc.example.com"}`)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	resp := parseCheckResponse(t, w)
	if resp["ok"] != true {
		t.Errorf("ok = %v, want true", resp["ok"])
	}
	if resp["health_response"] == nil {
		t.Error("missing health_response in successful check")
	}
}

func TestCheck_FailedBasicHealth_503(t *testing.T) {
	checker := &stubHealthChecker{result: port.HealthCheckResult{
		BasicStatusCode: 503,
		DeepResponse: &entity.DeepHealthResponse{
			Service: "svc", Version: "1", Status: "unhealthy",
			Dependencies: []entity.DependencyStatus{{Name: "db", Type: "database", Status: "unhealthy"}},
		},
	}}

	w := doCheck(t, checker, `{"hostname":"svc.example.com"}`)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	resp := parseCheckResponse(t, w)
	if resp["ok"] != false {
		t.Errorf("ok = %v, want false for 503", resp["ok"])
	}
	errMsg, _ := resp["error"].(string)
	if errMsg == "" {
		t.Error("expected error message for 503 status")
	}
}

func TestCheck_NilDeepResponse(t *testing.T) {
	checker := &stubHealthChecker{result: port.HealthCheckResult{
		BasicStatusCode: 200,
		DeepResponse:    nil,
	}}

	w := doCheck(t, checker, `{"hostname":"svc.example.com"}`)

	resp := parseCheckResponse(t, w)
	if resp["ok"] != false {
		t.Errorf("ok = %v, want false for nil deep response", resp["ok"])
	}
}

func TestCheck_MissingRequiredFields(t *testing.T) {
	tests := []struct {
		name     string
		deep     *entity.DeepHealthResponse
		wantErr  string
	}{
		{
			name:    "missing_service",
			deep:    &entity.DeepHealthResponse{Version: "1", Status: "healthy", Dependencies: []entity.DependencyStatus{{Name: "db", Type: "database", Status: "ok"}}},
			wantErr: "service",
		},
		{
			name:    "missing_version",
			deep:    &entity.DeepHealthResponse{Service: "svc", Status: "healthy", Dependencies: []entity.DependencyStatus{{Name: "db", Type: "database", Status: "ok"}}},
			wantErr: "version",
		},
		{
			name:    "missing_status",
			deep:    &entity.DeepHealthResponse{Service: "svc", Version: "1", Dependencies: []entity.DependencyStatus{{Name: "db", Type: "database", Status: "ok"}}},
			wantErr: "status",
		},
		{
			name:    "missing_dependencies",
			deep:    &entity.DeepHealthResponse{Service: "svc", Version: "1", Status: "healthy"},
			wantErr: "dependencies",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checker := &stubHealthChecker{result: port.HealthCheckResult{
				BasicStatusCode: 200,
				DeepResponse:    tt.deep,
			}}

			w := doCheck(t, checker, `{"hostname":"svc.example.com"}`)
			resp := parseCheckResponse(t, w)

			if resp["ok"] != false {
				t.Errorf("ok = %v, want false", resp["ok"])
			}
			errMsg, _ := resp["error"].(string)
			if errMsg == "" {
				t.Error("expected error message")
			}
		})
	}
}

func TestCheck_MissingHostname(t *testing.T) {
	checker := &stubHealthChecker{}
	w := doCheck(t, checker, `{}`)

	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", w.Code)
	}
}

func TestCheck_InvalidJSON(t *testing.T) {
	checker := &stubHealthChecker{}
	w := doCheck(t, checker, `not json`)

	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", w.Code)
	}
}
