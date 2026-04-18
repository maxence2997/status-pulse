package service

import (
	"testing"

	"github.com/maxence2997/status-pulse/internal/domain/entity"
)

func TestDetectContradiction(t *testing.T) {
	tests := []struct {
		name             string
		basicStatus      int
		resp             *entity.DeepHealthResponse
		wantStatus       entity.ServiceStatus
		wantNeedVerify   bool
		wantReasonSubstr string
	}{
		// A1: basic check failed → unhealthy
		{
			name:        "basic_check_failed",
			basicStatus: 503,
			resp:        nil,
			wantStatus:  entity.StatusUnhealthy,
		},
		// A2: basic check failed with non-200
		{
			name:        "basic_check_timeout",
			basicStatus: 0,
			resp:        nil,
			wantStatus:  entity.StatusUnhealthy,
		},

		// B1: no contradiction — all healthy
		{
			name:        "all_healthy",
			basicStatus: 200,
			resp: &entity.DeepHealthResponse{
				Status: "healthy",
				Dependencies: []entity.DependencyStatus{
					{Name: "postgres", Status: "healthy"},
				},
			},
			wantStatus: entity.StatusHealthy,
		},

		// B2: degraded reported — pass through
		{
			name:        "degraded_passthrough",
			basicStatus: 200,
			resp: &entity.DeepHealthResponse{
				Status: "degraded",
				Dependencies: []entity.DependencyStatus{
					{Name: "postgres", Status: "unhealthy"},
				},
			},
			wantStatus: entity.StatusDegraded,
		},

		// C1: 5XX threshold exceeded
		{
			name:        "5xx_threshold_exceeded",
			basicStatus: 200,
			resp: &entity.DeepHealthResponse{
				Status: "healthy",
				APIMetrics: &entity.APIMetrics{
					Since: "2026-04-18T08:00:00Z", Until: "2026-04-18T08:05:00Z",
					Endpoints: []entity.EndpointMetric{
						{Path: "POST /api/orders", Total: 100, Status5xx: 15},
					},
				},
			},
			wantStatus:       entity.StatusNeedVerify,
			wantNeedVerify:   true,
			wantReasonSubstr: `service reports "healthy", but 5XX ratio 15%`,
		},

		// C2: 5XX exactly at threshold — no flag (must exceed)
		{
			name:        "5xx_at_threshold",
			basicStatus: 200,
			resp: &entity.DeepHealthResponse{
				Status: "healthy",
				APIMetrics: &entity.APIMetrics{
					Since: "2026-04-18T08:00:00Z", Until: "2026-04-18T08:05:00Z",
					Endpoints: []entity.EndpointMetric{
						{Path: "GET /api/items", Total: 100, Status5xx: 10},
					},
				},
			},
			wantStatus: entity.StatusHealthy,
		},

		// C3: 5XX high but reported degraded — no flag (only flagged when healthy)
		{
			name:        "5xx_high_but_degraded",
			basicStatus: 200,
			resp: &entity.DeepHealthResponse{
				Status: "degraded",
				APIMetrics: &entity.APIMetrics{
					Since: "2026-04-18T08:00:00Z", Until: "2026-04-18T08:05:00Z",
					Endpoints: []entity.EndpointMetric{
						{Path: "POST /api/orders", Total: 100, Status5xx: 50},
					},
				},
			},
			wantStatus: entity.StatusDegraded,
		},

		// D1: dependency unhealthy but overall healthy
		{
			name:        "dependency_unhealthy",
			basicStatus: 200,
			resp: &entity.DeepHealthResponse{
				Status: "healthy",
				Dependencies: []entity.DependencyStatus{
					{Name: "postgres", Status: "healthy"},
					{Name: "redis", Status: "unhealthy", Message: "connection refused"},
				},
			},
			wantStatus:       entity.StatusNeedVerify,
			wantNeedVerify:   true,
			wantReasonSubstr: `service reports "healthy", but dependency "redis" is unhealthy`,
		},

		// D2: dependency degraded but overall healthy — no flag
		{
			name:        "dependency_degraded_overall_healthy",
			basicStatus: 200,
			resp: &entity.DeepHealthResponse{
				Status: "healthy",
				Dependencies: []entity.DependencyStatus{
					{Name: "redis", Status: "degraded"},
				},
			},
			wantStatus: entity.StatusHealthy,
		},

		// E1: multiple contradictions
		{
			name:        "multiple_contradictions",
			basicStatus: 200,
			resp: &entity.DeepHealthResponse{
				Status: "healthy",
				Dependencies: []entity.DependencyStatus{
					{Name: "postgres", Status: "unhealthy"},
				},
				APIMetrics: &entity.APIMetrics{
					Since: "2026-04-18T08:00:00Z", Until: "2026-04-18T08:05:00Z",
					Endpoints: []entity.EndpointMetric{
						{Path: "POST /api/orders", Total: 100, Status5xx: 20},
					},
				},
			},
			wantStatus:     entity.StatusNeedVerify,
			wantNeedVerify: true,
		},

		// F1: no deep response, basic 200
		{
			name:        "basic_200_no_deep",
			basicStatus: 200,
			resp:        nil,
			wantStatus:  entity.StatusHealthy,
		},

		// F2: zero total requests — no division by zero
		{
			name:        "zero_total_requests",
			basicStatus: 200,
			resp: &entity.DeepHealthResponse{
				Status: "healthy",
				APIMetrics: &entity.APIMetrics{
					Since: "2026-04-18T08:00:00Z", Until: "2026-04-18T08:05:00Z",
					Endpoints: []entity.EndpointMetric{
						{Path: "GET /api/items", Total: 0, Status5xx: 0},
					},
				},
			},
			wantStatus: entity.StatusHealthy,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := DetectContradiction(tt.basicStatus, tt.resp)

			if result.EffectiveStatus != tt.wantStatus {
				t.Errorf("EffectiveStatus = %q, want %q", result.EffectiveStatus, tt.wantStatus)
			}
			if result.NeedVerify != tt.wantNeedVerify {
				t.Errorf("NeedVerify = %v, want %v", result.NeedVerify, tt.wantNeedVerify)
			}
			if tt.wantReasonSubstr != "" && !containsSubstr(result.NeedVerifyReason, tt.wantReasonSubstr) {
				t.Errorf("NeedVerifyReason = %q, want to contain %q", result.NeedVerifyReason, tt.wantReasonSubstr)
			}
		})
	}
}

func containsSubstr(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
