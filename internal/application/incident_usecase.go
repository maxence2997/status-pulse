package application

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/maxence2997/status-pulse/internal/domain/entity"
	"github.com/maxence2997/status-pulse/internal/domain/port"
	domainsvc "github.com/maxence2997/status-pulse/internal/domain/service"
)

type IncidentUseCase struct {
	incidentRepo port.IncidentRepository
	updateRepo   port.IncidentUpdateRepository
	subRepo      port.NotificationSubscriptionRepository
	notifier     port.Notifier
	logger       *zap.Logger
}

func NewIncidentUseCase(
	incidentRepo port.IncidentRepository,
	updateRepo port.IncidentUpdateRepository,
	subRepo port.NotificationSubscriptionRepository,
	notifier port.Notifier,
	logger *zap.Logger,
) *IncidentUseCase {
	return &IncidentUseCase{
		incidentRepo: incidentRepo,
		updateRepo:   updateRepo,
		subRepo:      subRepo,
		notifier:     notifier,
		logger:       logger,
	}
}

func (uc *IncidentUseCase) Create(ctx context.Context, i *entity.Incident) error {
	if err := uc.incidentRepo.Create(ctx, i); err != nil {
		return fmt.Errorf("create incident: %w", err)
	}

	uc.notifyIncidentCreated(ctx, i)
	return nil
}

func (uc *IncidentUseCase) AddUpdate(ctx context.Context, u *entity.IncidentUpdate) error {
	incident, err := uc.incidentRepo.GetByID(ctx, u.IncidentID)
	if err != nil {
		return fmt.Errorf("get incident: %w", err)
	}
	if incident == nil {
		return fmt.Errorf("incident not found: %s", u.IncidentID)
	}

	if !incident.Status.CanTransitionTo(u.Status) {
		return fmt.Errorf("invalid transition from %s to %s", incident.Status, u.Status)
	}

	if err := uc.updateRepo.Create(ctx, u); err != nil {
		return fmt.Errorf("create incident update: %w", err)
	}

	incident.Status = u.Status
	if err := uc.incidentRepo.Update(ctx, incident); err != nil {
		return fmt.Errorf("update incident status: %w", err)
	}

	uc.notifyIncidentUpdated(ctx, incident, u)
	return nil
}

func (uc *IncidentUseCase) GetByID(ctx context.Context, id uuid.UUID) (*entity.Incident, []entity.IncidentUpdate, error) {
	incident, err := uc.incidentRepo.GetByID(ctx, id)
	if err != nil {
		return nil, nil, fmt.Errorf("get incident: %w", err)
	}
	if incident == nil {
		return nil, nil, nil
	}

	updates, err := uc.updateRepo.ListByIncidentID(ctx, id)
	if err != nil {
		return nil, nil, fmt.Errorf("list incident updates: %w", err)
	}

	return incident, updates, nil
}

func (uc *IncidentUseCase) ListActive(ctx context.Context) ([]entity.Incident, error) {
	return uc.incidentRepo.ListActive(ctx)
}

func (uc *IncidentUseCase) notifyIncidentCreated(ctx context.Context, incident *entity.Incident) {
	for _, sid := range incident.ServiceIDs {
		subs, err := uc.subRepo.ListByEntity(ctx, "service", sid)
		if err != nil {
			uc.logger.Error("list subscribers for notification",
				zap.String("service_id", sid.String()),
				zap.Error(err),
			)
			continue
		}
		for _, sub := range subs {
			notif := domainsvc.BuildIncidentCreatedNotification(*incident, sub)
			if err := uc.notifier.Send(ctx, notif); err != nil {
				uc.logger.Error("send incident notification",
					zap.String("email", sub.UserEmail),
					zap.Error(err),
				)
			}
		}
	}
}

func (uc *IncidentUseCase) notifyIncidentUpdated(ctx context.Context, incident *entity.Incident, update *entity.IncidentUpdate) {
	for _, sid := range incident.ServiceIDs {
		subs, err := uc.subRepo.ListByEntity(ctx, "service", sid)
		if err != nil {
			uc.logger.Error("list subscribers for notification",
				zap.String("service_id", sid.String()),
				zap.Error(err),
			)
			continue
		}
		for _, sub := range subs {
			notif := domainsvc.BuildIncidentUpdateNotification(*incident, *update, sub)
			if err := uc.notifier.Send(ctx, notif); err != nil {
				uc.logger.Error("send incident notification",
					zap.String("email", sub.UserEmail),
					zap.Error(err),
				)
			}
		}
	}
}
