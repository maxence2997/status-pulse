package service

import (
	"fmt"
	"strings"
	"time"

	"github.com/maxence2997/status-pulse/internal/domain/entity"
	"github.com/maxence2997/status-pulse/internal/domain/port"
)

// ─── Certificate Expiry Notification ─────────────────────────────────────────

func BuildCertExpiryNotification(domain string, daysRemaining int, expiresAt time.Time, sub entity.NotificationSubscription) port.Notification {
	urgency := "Reminder"
	if daysRemaining <= 3 {
		urgency = "URGENT"
	} else if daysRemaining <= 7 {
		urgency = "Warning"
	}

	subject := fmt.Sprintf("[StatusPulse] %s: Certificate for %s expires in %d days", urgency, domain, daysRemaining)

	body := fmt.Sprintf(`Certificate Expiry Alert
========================

Domain:       %s
Expires At:   %s
Days Left:    %d

Action Required:
Renew the TLS certificate before expiration to avoid service disruption.

---
You are receiving this because you subscribed to domain "%s" on StatusPulse.`,
		domain,
		expiresAt.Format("2006/01/02 15:04 UTC"),
		daysRemaining,
		domain,
	)

	return port.Notification{
		Channel: string(sub.Channel),
		To:      sub.UserEmail,
		Subject: subject,
		Body:    body,
	}
}

// ─── Certificate Error Notification ──────────────────────────────────────────

func BuildCertErrorNotification(domain string, errorMsg string, sub entity.NotificationSubscription) port.Notification {
	subject := fmt.Sprintf("[StatusPulse] ERROR: Certificate check failed for %s", domain)

	body := fmt.Sprintf(`Certificate Check Error
=======================

Domain:       %s
Error:        %s

Action Required:
Verify DNS resolution, network connectivity, and TLS configuration for this domain.

---
You are receiving this because you subscribed to domain "%s" on StatusPulse.`,
		domain,
		errorMsg,
		domain,
	)

	return port.Notification{
		Channel: string(sub.Channel),
		To:      sub.UserEmail,
		Subject: subject,
		Body:    body,
	}
}

// ─── Service Health Change Notification ──────────────────────────────────────

func BuildHealthChangeNotification(svc entity.Service, hc entity.HealthCheck, sub entity.NotificationSubscription) port.Notification {
	status := string(hc.EffectiveStatus)
	subject := fmt.Sprintf("[StatusPulse] %s is %s", svc.Name, strings.ToUpper(status))

	var detail string
	if hc.NeedVerify {
		detail = fmt.Sprintf("Contradiction Detected:\n%s", hc.NeedVerifyReason)
	} else {
		detail = fmt.Sprintf("Status: %s", status)
	}

	body := fmt.Sprintf(`Service Health Alert
====================

Service:      %s
Hostname:     %s
Status:       %s
Checked At:   %s

%s

---
You are receiving this because you subscribed to service "%s" on StatusPulse.`,
		svc.Name,
		svc.Domain,
		strings.ToUpper(status),
		hc.CheckedAt.Format("2006/01/02 15:04 UTC"),
		detail,
		svc.Name,
	)

	return port.Notification{
		Channel: string(sub.Channel),
		To:      sub.UserEmail,
		Subject: subject,
		Body:    body,
	}
}

// ─── Incident Notification ───────────────────────────────────────────────────

func BuildIncidentCreatedNotification(incident entity.Incident, sub entity.NotificationSubscription) port.Notification {
	subject := fmt.Sprintf("[StatusPulse] Incident: %s", incident.Title)

	body := fmt.Sprintf(`New Incident Created
====================

Title:        %s
Status:       %s
Created By:   %s
Created At:   %s

Description:
%s

---
You are receiving this because you subscribed to an affected service on StatusPulse.`,
		incident.Title,
		strings.ToUpper(string(incident.Status)),
		incident.CreatedBy,
		incident.CreatedAt.Format("2006/01/02 15:04 UTC"),
		incident.Description,
	)

	return port.Notification{
		Channel: string(sub.Channel),
		To:      sub.UserEmail,
		Subject: subject,
		Body:    body,
	}
}

func BuildIncidentUpdateNotification(incident entity.Incident, update entity.IncidentUpdate, sub entity.NotificationSubscription) port.Notification {
	subject := fmt.Sprintf("[StatusPulse] Incident Update [%s]: %s", strings.ToUpper(string(update.Status)), incident.Title)

	body := fmt.Sprintf(`Incident Updated
================

Title:        %s
New Status:   %s
Updated By:   %s
Updated At:   %s

Message:
%s

---
You are receiving this because you subscribed to an affected service on StatusPulse.`,
		incident.Title,
		strings.ToUpper(string(update.Status)),
		update.CreatedBy,
		update.CreatedAt.Format("2006/01/02 15:04 UTC"),
		update.Message,
	)

	return port.Notification{
		Channel: string(sub.Channel),
		To:      sub.UserEmail,
		Subject: subject,
		Body:    body,
	}
}
