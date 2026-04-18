package application

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"

	"github.com/maxence2997/status-pulse/internal/domain/entity"
	"github.com/maxence2997/status-pulse/internal/domain/port"
	domainsvc "github.com/maxence2997/status-pulse/internal/domain/service"
)

type CertCheckUseCase struct {
	certChecker   port.CertChecker
	certCheckRepo port.DomainCertCheckRepository
	certNotifRepo port.DomainCertNotificationRepository
	subRepo       port.NotificationSubscriptionRepository
	notifier      port.Notifier
	logger        *zap.Logger
}

func NewCertCheckUseCase(
	certChecker port.CertChecker,
	certCheckRepo port.DomainCertCheckRepository,
	certNotifRepo port.DomainCertNotificationRepository,
	subRepo port.NotificationSubscriptionRepository,
	notifier port.Notifier,
	logger *zap.Logger,
) *CertCheckUseCase {
	return &CertCheckUseCase{
		certChecker:   certChecker,
		certCheckRepo: certCheckRepo,
		certNotifRepo: certNotifRepo,
		subRepo:       subRepo,
		notifier:      notifier,
		logger:        logger,
	}
}

// Execute checks the TLS certificate for the given domain, persists the result,
// and sends notifications if expiry thresholds are crossed.
func (uc *CertCheckUseCase) Execute(ctx context.Context, d *entity.Domain) (*entity.DomainCertCheck, error) {
	result := uc.certChecker.Check(ctx, d.Domain)
	now := time.Now()

	check := &entity.DomainCertCheck{
		DomainID: d.ID,
	}

	if result.Error != nil {
		check.Status = entity.CertStatusError
		check.ErrorMsg = result.Error.Error()
		uc.logger.Error("cert check failed",
			zap.String("domain", d.Domain),
			zap.Error(result.Error),
		)
	} else {
		check.ExpiresAt = result.ExpiresAt
		check.Status = domainsvc.DetermineCertStatus(*result.ExpiresAt, now)
	}

	if err := uc.certCheckRepo.Create(ctx, check); err != nil {
		return nil, fmt.Errorf("persist cert check: %w", err)
	}

	// Notification: only for critical (≤7d), expired, or error.
	// normal and expiring_soon do not trigger notifications.
	switch check.Status {
	case entity.CertStatusCritical, entity.CertStatusExpired:
		uc.notifyCertExpiry(ctx, d, check, result.ExpiresAt, now)
	case entity.CertStatusError:
		uc.notifyCertError(ctx, d, check)
	}

	return check, nil
}

func (uc *CertCheckUseCase) notifyCertExpiry(ctx context.Context, d *entity.Domain, check *entity.DomainCertCheck, expiresAt *time.Time, now time.Time) {
	if expiresAt == nil {
		return
	}

	alreadyNotified := make(map[int]bool)
	for _, threshold := range domainsvc.ReminderThresholds {
		exists, err := uc.certNotifRepo.ExistsByDomainAndDays(ctx, d.ID, threshold)
		if err != nil {
			uc.logger.Error("check notification existence", zap.Error(err))
			continue
		}
		alreadyNotified[threshold] = exists
	}

	due := domainsvc.DueThresholds(*expiresAt, now, alreadyNotified)
	if len(due) == 0 {
		return
	}

	subs, err := uc.subRepo.ListByEntity(ctx, "domain", d.ID)
	if err != nil {
		uc.logger.Error("list domain subscribers", zap.String("domain", d.Domain), zap.Error(err))
		return
	}

	for _, threshold := range due {
		for _, sub := range subs {
			notif := domainsvc.BuildCertExpiryNotification(d.Domain, threshold, *expiresAt, sub)
			if err := uc.notifier.Send(ctx, notif); err != nil {
				uc.logger.Error("send cert notification",
					zap.String("domain", d.Domain),
					zap.String("email", sub.UserEmail),
					zap.Error(err),
				)
			}
		}

		if err := uc.certNotifRepo.Create(ctx, &entity.DomainCertNotification{
			DomainID:   d.ID,
			DaysBefore: threshold,
		}); err != nil {
			uc.logger.Error("record cert notification", zap.Error(err))
		}
	}
}

func (uc *CertCheckUseCase) notifyCertError(ctx context.Context, d *entity.Domain, check *entity.DomainCertCheck) {
	subs, err := uc.subRepo.ListByEntity(ctx, "domain", d.ID)
	if err != nil {
		uc.logger.Error("list domain subscribers", zap.String("domain", d.Domain), zap.Error(err))
		return
	}

	for _, sub := range subs {
		notif := domainsvc.BuildCertErrorNotification(d.Domain, check.ErrorMsg, sub)
		if err := uc.notifier.Send(ctx, notif); err != nil {
			uc.logger.Error("send cert error notification",
				zap.String("domain", d.Domain),
				zap.String("email", sub.UserEmail),
				zap.Error(err),
			)
		}
	}
}
