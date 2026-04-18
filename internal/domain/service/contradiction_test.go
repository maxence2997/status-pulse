package service

import (
	"strings"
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
		// ── Basic check ──────────────────────────────────────────────
		{
			name:        "basic_check_failed",
			basicStatus: 503,
			resp:        nil,
			wantStatus:  entity.StatusUnhealthy,
		},
		{
			name:        "basic_check_timeout",
			basicStatus: 0,
			resp:        nil,
			wantStatus:  entity.StatusUnhealthy,
		},
		{
			name:        "basic_200_no_deep",
			basicStatus: 200,
			resp:        nil,
			wantStatus:  entity.StatusHealthy,
		},

		// ── No contradiction (accurate reporting) ────────────────────
		{
			name:        "all_healthy",
			basicStatus: 200,
			resp: &entity.DeepHealthResponse{
				Status:       "healthy",
				Dependencies: []entity.DependencyStatus{{Name: "postgres", Status: "healthy"}},
			},
			wantStatus: entity.StatusHealthy,
		},
		{
			name:        "zero_total_requests",
			basicStatus: 200,
			resp: &entity.DeepHealthResponse{
				Status: "healthy",
				APIMetrics: &entity.APIMetrics{
					Since: "2026-04-18T08:00:00Z", Until: "2026-04-18T08:05:00Z",
					Endpoints: []entity.EndpointMetric{{Path: "GET /api/items", Total: 0, Status5xx: 0}},
				},
			},
			wantStatus: entity.StatusHealthy,
		},
		{
			name:        "5xx_at_degraded_threshold_exactly",
			basicStatus: 200,
			resp: &entity.DeepHealthResponse{
				Status: "healthy",
				APIMetrics: &entity.APIMetrics{
					Since: "2026-04-18T08:00:00Z", Until: "2026-04-18T08:05:00Z",
					Endpoints: []entity.EndpointMetric{{Path: "GET /api/items", Total: 100, Status5xx: 10}},
				},
			},
			wantStatus: entity.StatusHealthy,
		},

		// ── Over-reporting (self-escalation) — always accepted ───────
		{
			name:        "over_report_degraded_as_unhealthy",
			basicStatus: 200,
			resp: &entity.DeepHealthResponse{
				Status:       "unhealthy",
				Dependencies: []entity.DependencyStatus{{Name: "redis", Status: "degraded"}},
			},
			wantStatus: entity.StatusUnhealthy, // service says worse → accept
		},
		{
			name:        "over_report_healthy_as_degraded",
			basicStatus: 200,
			resp: &entity.DeepHealthResponse{
				Status:       "degraded",
				Dependencies: []entity.DependencyStatus{{Name: "postgres", Status: "healthy"}},
			},
			wantStatus: entity.StatusDegraded, // service says worse → accept
		},
		{
			name:        "dep_unhealthy_service_says_unhealthy",
			basicStatus: 200,
			resp: &entity.DeepHealthResponse{
				Status:       "unhealthy",
				Dependencies: []entity.DependencyStatus{{Name: "postgres", Status: "unhealthy"}},
			},
			wantStatus: entity.StatusUnhealthy, // matches expected → accept
		},

		// ── Under-reporting: healthy when should be degraded ─────────
		{
			name:        "5xx_15pct_reports_healthy",
			basicStatus: 200,
			resp: &entity.DeepHealthResponse{
				Status: "healthy",
				APIMetrics: &entity.APIMetrics{
					Since: "2026-04-18T08:00:00Z", Until: "2026-04-18T08:05:00Z",
					Endpoints: []entity.EndpointMetric{{Path: "POST /api/orders", Total: 100, Status5xx: 15}},
				},
			},
			wantStatus:       entity.StatusNeedVerify,
			wantNeedVerify:   true,
			wantReasonSubstr: `service reports "healthy", but 5XX ratio 15%`,
		},
		{
			name:        "dep_degraded_reports_healthy",
			basicStatus: 200,
			resp: &entity.DeepHealthResponse{
				Status:       "healthy",
				Dependencies: []entity.DependencyStatus{{Name: "redis", Status: "degraded", Message: "high latency"}},
			},
			wantStatus:       entity.StatusNeedVerify,
			wantNeedVerify:   true,
			wantReasonSubstr: `service reports "healthy", but dependency "redis" is degraded`,
		},

		// ── Under-reporting: healthy when should be unhealthy ────────
		{
			name:        "dep_unhealthy_reports_healthy",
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
		{
			name:        "5xx_60pct_reports_healthy",
			basicStatus: 200,
			resp: &entity.DeepHealthResponse{
				Status: "healthy",
				APIMetrics: &entity.APIMetrics{
					Since: "2026-04-18T08:00:00Z", Until: "2026-04-18T08:05:00Z",
					Endpoints: []entity.EndpointMetric{{Path: "POST /api/orders", Total: 100, Status5xx: 60}},
				},
			},
			wantStatus:       entity.StatusNeedVerify,
			wantNeedVerify:   true,
			wantReasonSubstr: `service reports "healthy", but 5XX ratio 60%`,
		},

		// ── Under-reporting: degraded when should be unhealthy ───────
		{
			name:        "dep_unhealthy_5xx_30pct_reports_degraded",
			basicStatus: 200,
			resp: &entity.DeepHealthResponse{
				Status: "degraded",
				Dependencies: []entity.DependencyStatus{
					{Name: "redis", Status: "unhealthy", Message: "connection refused"},
				},
				APIMetrics: &entity.APIMetrics{
					Since: "2026-04-18T08:00:00Z", Until: "2026-04-18T08:05:00Z",
					Endpoints: []entity.EndpointMetric{{Path: "POST /api/orders", Total: 100, Status5xx: 30}},
				},
			},
			wantStatus:       entity.StatusNeedVerify,
			wantNeedVerify:   true,
			wantReasonSubstr: `service reports "degraded"`,
		},
		{
			name:        "5xx_55pct_reports_degraded",
			basicStatus: 200,
			resp: &entity.DeepHealthResponse{
				Status: "degraded",
				APIMetrics: &entity.APIMetrics{
					Since: "2026-04-18T08:00:00Z", Until: "2026-04-18T08:05:00Z",
					Endpoints: []entity.EndpointMetric{{Path: "POST /api/pay", Total: 100, Status5xx: 55}},
				},
			},
			wantStatus:       entity.StatusNeedVerify,
			wantNeedVerify:   true,
			wantReasonSubstr: `service reports "degraded", but 5XX ratio 55%`,
		},

		// ── Degraded reports degraded (accurate, 5XX between 10-50%) ─
		{
			name:        "5xx_30pct_reports_degraded_accurate",
			basicStatus: 200,
			resp: &entity.DeepHealthResponse{
				Status: "degraded",
				APIMetrics: &entity.APIMetrics{
					Since: "2026-04-18T08:00:00Z", Until: "2026-04-18T08:05:00Z",
					Endpoints: []entity.EndpointMetric{{Path: "POST /api/orders", Total: 100, Status5xx: 30}},
				},
			},
			wantStatus: entity.StatusDegraded, // 30% → expected degraded, reports degraded → OK
		},

		// ── Multiple contradictions ──────────────────────────────────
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
					Endpoints: []entity.EndpointMetric{{Path: "POST /api/orders", Total: 100, Status5xx: 20}},
				},
			},
			wantStatus:     entity.StatusNeedVerify,
			wantNeedVerify: true,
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
			if tt.wantReasonSubstr != "" && !strings.Contains(result.NeedVerifyReason, tt.wantReasonSubstr) {
				t.Errorf("NeedVerifyReason = %q, want to contain %q", result.NeedVerifyReason, tt.wantReasonSubstr)
			}
		})
	}
}
