package service

import (
	"fmt"
	"strings"

	"github.com/maxence2997/status-pulse/internal/domain/entity"
)

const (
	// 5XX ratio thresholds for expected severity.
	fiveXXDegradedThreshold  = 0.10 // >10% → expected at least degraded
	fiveXXUnhealthyThreshold = 0.50 // >50% → expected at least unhealthy
)

// severity maps status to a numeric level for comparison.
// Higher = more severe. Only used internally for ordering.
var severity = map[entity.ServiceStatus]int{
	entity.StatusHealthy:  0,
	entity.StatusDegraded: 1,
	entity.StatusUnhealthy: 2,
}

// ContradictionResult holds the outcome of contradiction detection.
type ContradictionResult struct {
	EffectiveStatus  entity.ServiceStatus
	NeedVerify       bool
	NeedVerifyReason string
}

// DetectContradiction applies the "trust but verify" rules to a deep health
// check response. It flags services that under-report their severity but
// accepts services that over-report (self-escalation is always allowed).
//
// Rules:
//  1. If basicStatusCode != 200 → forced unhealthy, skip deep check.
//  2. Compute expected severity from data:
//     - Any dependency unhealthy OR any endpoint 5XX >50% → expected unhealthy
//     - Any dependency degraded OR any endpoint 5XX >10% → expected degraded
//     - Otherwise → expected healthy
//  3. If service reports lower severity than expected → need_verify.
func DetectContradiction(basicStatusCode int, resp *entity.DeepHealthResponse) ContradictionResult {
	// Rule 1: basic check failed.
	if basicStatusCode != 200 {
		return ContradictionResult{
			EffectiveStatus: entity.StatusUnhealthy,
		}
	}

	// No deep response available — trust basic check.
	if resp == nil {
		return ContradictionResult{
			EffectiveStatus: entity.StatusHealthy,
		}
	}

	reportedStatus := entity.ServiceStatus(resp.Status)

	// Rule 2: compute expected severity from data.
	expectedStatus := entity.StatusHealthy
	var reasons []string

	// Check dependencies.
	for _, dep := range resp.Dependencies {
		switch dep.Status {
		case string(entity.StatusUnhealthy):
			expectedStatus = raiseStatus(expectedStatus, entity.StatusUnhealthy)
			msg := fmt.Sprintf("dependency %q is unhealthy", dep.Name)
			if dep.Message != "" {
				msg += ": " + dep.Message
			}
			reasons = append(reasons, msg)
		case string(entity.StatusDegraded):
			expectedStatus = raiseStatus(expectedStatus, entity.StatusDegraded)
			msg := fmt.Sprintf("dependency %q is degraded", dep.Name)
			if dep.Message != "" {
				msg += ": " + dep.Message
			}
			reasons = append(reasons, msg)
		}
	}

	// Check API metrics.
	if resp.APIMetrics != nil {
		for _, ep := range resp.APIMetrics.Endpoints {
			if ep.Total == 0 {
				continue
			}
			ratio := float64(ep.Status5xx) / float64(ep.Total)
			if ratio > fiveXXUnhealthyThreshold {
				expectedStatus = raiseStatus(expectedStatus, entity.StatusUnhealthy)
				reasons = append(reasons, fmt.Sprintf(
					"5XX ratio %.0f%% on %s exceeds %.0f%% threshold",
					ratio*100, ep.Path, fiveXXUnhealthyThreshold*100,
				))
			} else if ratio > fiveXXDegradedThreshold {
				expectedStatus = raiseStatus(expectedStatus, entity.StatusDegraded)
				reasons = append(reasons, fmt.Sprintf(
					"5XX ratio %.0f%% on %s exceeds %.0f%% threshold",
					ratio*100, ep.Path, fiveXXDegradedThreshold*100,
				))
			}
		}
	}

	// Rule 3: flag if service under-reports severity.
	// Over-reporting (service says worse than data suggests) is always accepted.
	if severity[reportedStatus] < severity[expectedStatus] {
		return ContradictionResult{
			EffectiveStatus:  entity.StatusNeedVerify,
			NeedVerify:       true,
			NeedVerifyReason: fmt.Sprintf("service reports %q, but %s", reportedStatus, strings.Join(reasons, "; ")),
		}
	}

	return ContradictionResult{
		EffectiveStatus: reportedStatus,
	}
}

// raiseStatus returns the more severe of the two statuses.
func raiseStatus(current, candidate entity.ServiceStatus) entity.ServiceStatus {
	if severity[candidate] > severity[current] {
		return candidate
	}
	return current
}
