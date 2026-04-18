package service

import (
	"fmt"
	"strings"

	"github.com/maxence2997/status-pulse/internal/domain/entity"
)

// 5XX error rate threshold for need_verify flagging.
const fiveXXThreshold = 0.10

// ContradictionResult holds the outcome of contradiction detection.
type ContradictionResult struct {
	EffectiveStatus entity.ServiceStatus
	NeedVerify      bool
	NeedVerifyReason string
}

// DetectContradiction applies the "trust but verify" rules to a deep health
// check response. It does not modify the input.
//
// Rules:
//  1. If basicStatusCode != 200 → unhealthy, skip deep check.
//  2. If any endpoint 5XX ratio > 10% but reported healthy → need_verify.
//  3. If any dependency unhealthy but reported healthy → need_verify.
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
	var reasons []string

	// Rule 2: 5XX ratio check (only if reported healthy).
	if reportedStatus == entity.StatusHealthy && resp.APIMetrics != nil {
		for _, ep := range resp.APIMetrics.Endpoints {
			if ep.Total == 0 {
				continue
			}
			ratio := float64(ep.Status5xx) / float64(ep.Total)
			if ratio > fiveXXThreshold {
				reasons = append(reasons, fmt.Sprintf(
					"5XX ratio %.0f%% on %s exceeds %.0f%% threshold",
					ratio*100, ep.Path, fiveXXThreshold*100,
				))
			}
		}
	}

	// Rule 3: dependency status check (only if reported healthy).
	if reportedStatus == entity.StatusHealthy {
		for _, dep := range resp.Dependencies {
			if dep.Status == string(entity.StatusUnhealthy) {
				msg := fmt.Sprintf("dependency %q is unhealthy", dep.Name)
				if dep.Message != "" {
					msg += ": " + dep.Message
				}
				reasons = append(reasons, msg)
			}
		}
	}

	if len(reasons) > 0 {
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
