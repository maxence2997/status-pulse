package application

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/maxence-charriere/status-pulse/internal/domain/entity"
	"github.com/maxence-charriere/status-pulse/internal/domain/port"
)

type SubscriptionUseCase struct {
	subRepo port.NotificationSubscriptionRepository
}

func NewSubscriptionUseCase(subRepo port.NotificationSubscriptionRepository) *SubscriptionUseCase {
	return &SubscriptionUseCase{subRepo: subRepo}
}

func (uc *SubscriptionUseCase) Subscribe(ctx context.Context, sub *entity.NotificationSubscription) error {
	if err := uc.subRepo.Create(ctx, sub); err != nil {
		return fmt.Errorf("create subscription: %w", err)
	}
	return nil
}

func (uc *SubscriptionUseCase) Unsubscribe(ctx context.Context, id uuid.UUID) error {
	if err := uc.subRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete subscription: %w", err)
	}
	return nil
}

func (uc *SubscriptionUseCase) ListByUser(ctx context.Context, email string) ([]entity.NotificationSubscription, error) {
	return uc.subRepo.ListByUserEmail(ctx, email)
}
