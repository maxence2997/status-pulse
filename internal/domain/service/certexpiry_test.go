package service

import (
	"testing"
	"time"

	"github.com/maxence2997/status-pulse/internal/domain/entity"
)

func TestDetermineCertStatus(t *testing.T) {
	now := time.Date(2026, 4, 17, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name      string
		expiresAt time.Time
		want      entity.CertStatus
	}{
		// A1: expired
		{"expired_yesterday", now.Add(-24 * time.Hour), entity.CertStatusExpired},
		{"expired_just_now", now.Add(-1 * time.Minute), entity.CertStatusExpired},

		// B1: critical (≤7 days)
		{"expires_in_1_day", now.Add(1 * 24 * time.Hour), entity.CertStatusCritical},
		{"expires_in_3_days", now.Add(3 * 24 * time.Hour), entity.CertStatusCritical},
		{"expires_in_7_days", now.Add(7 * 24 * time.Hour), entity.CertStatusCritical},

		// C1: expiring soon (8-30 days)
		{"expires_in_8_days", now.Add(8 * 24 * time.Hour), entity.CertStatusExpiringSoon},
		{"expires_in_14_days", now.Add(14 * 24 * time.Hour), entity.CertStatusExpiringSoon},
		{"expires_in_29_days", now.Add(29 * 24 * time.Hour), entity.CertStatusExpiringSoon},
		{"expires_in_30_days", now.Add(30 * 24 * time.Hour), entity.CertStatusExpiringSoon},

		// D1: normal (>30 days)
		{"expires_in_31_days", now.Add(31 * 24 * time.Hour), entity.CertStatusNormal},
		{"expires_in_90_days", now.Add(90 * 24 * time.Hour), entity.CertStatusNormal},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DetermineCertStatus(tt.expiresAt, now)
			if got != tt.want {
				t.Errorf("DetermineCertStatus() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDueThresholds(t *testing.T) {
	now := time.Date(2026, 4, 17, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name            string
		expiresAt       time.Time
		alreadyNotified map[int]bool
		want            []int
	}{
		// A1: far away — no thresholds due
		{
			name:      "60_days_away",
			expiresAt: now.Add(60 * 24 * time.Hour),
			want:      nil,
		},

		// B1: 25 days away — 30-day threshold due
		{
			name:      "25_days_away",
			expiresAt: now.Add(25 * 24 * time.Hour),
			want:      []int{30},
		},

		// B2: 25 days away but 30 already notified
		{
			name:            "25_days_already_notified_30",
			expiresAt:       now.Add(25 * 24 * time.Hour),
			alreadyNotified: map[int]bool{30: true},
			want:            nil,
		},

		// C1: 5 days away — 30, 14, 7 due
		{
			name:      "5_days_away",
			expiresAt: now.Add(5 * 24 * time.Hour),
			want:      []int{30, 14, 7},
		},

		// C2: 5 days away, some already notified
		{
			name:            "5_days_partial_notified",
			expiresAt:       now.Add(5 * 24 * time.Hour),
			alreadyNotified: map[int]bool{30: true, 14: true},
			want:            []int{7},
		},

		// D1: 2 days away — all thresholds due
		{
			name:      "2_days_away",
			expiresAt: now.Add(2 * 24 * time.Hour),
			want:      []int{30, 14, 7, 3},
		},

		// E1: already expired — no notifications
		{
			name:      "already_expired",
			expiresAt: now.Add(-1 * 24 * time.Hour),
			want:      nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			notified := tt.alreadyNotified
			if notified == nil {
				notified = map[int]bool{}
			}
			got := DueThresholds(tt.expiresAt, now, notified)

			if len(got) != len(tt.want) {
				t.Fatalf("DueThresholds() = %v, want %v", got, tt.want)
			}
			for i, v := range got {
				if v != tt.want[i] {
					t.Errorf("DueThresholds()[%d] = %d, want %d", i, v, tt.want[i])
				}
			}
		})
	}
}
