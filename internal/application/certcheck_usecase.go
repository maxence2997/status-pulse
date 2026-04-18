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

	// Send notifications for due thresholds.
	if result.ExpiresAt != nil {
		alreadyNotified := make(map[int]bool)
		for _, threshold := range domainsvc.ReminderThresholds {
			exists, err := uc.certNotifRepo.ExistsByDomainAndDays(ctx, d.ID, threshold)
			if err != nil {
				uc.logger.Error("check notification existence", zap.Error(err))
				continue
			}
			alreadyNotified[threshold] = exists
		}

		due := domainsvc.DueThresholds(*result.ExpiresAt, now, alreadyNotified)
		if len(due) > 0 {
			subs, err := uc.subRepo.ListByEntity(ctx, "domain", d.ID)
			if err != nil {
				uc.logger.Error("list domain subscribers", zap.String("domain", d.Domain), zap.Error(err))
			}

			for _, threshold := range due {
				for _, sub := range subs {
					if err := uc.notifier.Send(ctx, port.Notification{
						Channel: string(sub.Channel),
						To:      sub.UserEmail,
						Subject: fmt.Sprintf("Certificate expiring: %s (%d days)", d.Domain, threshold),
						Body:    fmt.Sprintf("The TLS certificate for %s expires in %d days (at %s).", d.Domain, threshold, result.ExpiresAt.Format(time.RFC3339)),
					}); err != nil {
						uc.logger.Error("send cert notification",
							zap.String("domain", d.Domain),
							zap.String("email", sub.UserEmail),
							zap.Error(err),
						)
					}
				}

				// Record that we notified for this threshold.
				if err := uc.certNotifRepo.Create(ctx, &entity.DomainCertNotification{
					DomainID:   d.ID,
					DaysBefore: threshold,
				}); err != nil {
					uc.logger.Error("record cert notification", zap.Error(err))
				}
			}
		}
	}

	return check, nil
}
