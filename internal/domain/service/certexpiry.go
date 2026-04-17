package service

import (
	"time"

	"github.com/maxence-charriere/status-pulse/internal/domain/entity"
)

// ReminderThresholds defines the fixed days-before-expiry at which
// notifications are sent: 30, 14, 7, 3 days.
var ReminderThresholds = []int{30, 14, 7, 3}

// DetermineCertStatus computes the certificate status based on the
// expiry date relative to now.
func DetermineCertStatus(expiresAt time.Time, now time.Time) entity.CertStatus {
	if now.After(expiresAt) {
		return entity.CertStatusExpired
	}

	daysRemaining := int(time.Until(expiresAt).Hours() / 24)
	if now.Before(expiresAt) {
		daysRemaining = int(expiresAt.Sub(now).Hours() / 24)
	}

	// Expiring soon if within the largest threshold window.
	if daysRemaining <= ReminderThresholds[0] {
		return entity.CertStatusExpiringSoon
	}

	return entity.CertStatusNormal
}

// DueThresholds returns the reminder thresholds that should trigger a
// notification for a certificate expiring at expiresAt. It excludes
// thresholds that have already been notified (tracked by alreadyNotified).
func DueThresholds(expiresAt time.Time, now time.Time, alreadyNotified map[int]bool) []int {
	if now.After(expiresAt) {
		return nil
	}

	daysRemaining := int(expiresAt.Sub(now).Hours() / 24)

	var due []int
	for _, threshold := range ReminderThresholds {
		if daysRemaining <= threshold && !alreadyNotified[threshold] {
			due = append(due, threshold)
		}
	}
	return due
}
