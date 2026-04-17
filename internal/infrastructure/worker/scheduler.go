package worker

import (
	"context"
	"sync"
	"time"

	"go.uber.org/zap"

	"github.com/maxence-charriere/status-pulse/internal/application"
	"github.com/maxence-charriere/status-pulse/internal/domain/entity"
	"github.com/maxence-charriere/status-pulse/internal/domain/port"
)

// HealthCheckScheduler runs health checks for all registered services
// at their configured intervals.
type HealthCheckScheduler struct {
	serviceRepo port.ServiceRepository
	hcUseCase   *application.HealthCheckUseCase
	logger      *zap.Logger
	concurrency int

	mu       sync.Mutex
	timers   map[string]*time.Timer // service ID → timer
	cancelFn context.CancelFunc
}

func NewHealthCheckScheduler(
	serviceRepo port.ServiceRepository,
	hcUseCase *application.HealthCheckUseCase,
	logger *zap.Logger,
	concurrency int,
) *HealthCheckScheduler {
	if concurrency <= 0 {
		concurrency = 10
	}
	return &HealthCheckScheduler{
		serviceRepo: serviceRepo,
		hcUseCase:   hcUseCase,
		logger:      logger,
		concurrency: concurrency,
		timers:      make(map[string]*time.Timer),
	}
}

// Start begins scheduling health checks for all services.
// It blocks until ctx is cancelled.
func (s *HealthCheckScheduler) Start(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	s.cancelFn = cancel
	defer cancel()

	sem := make(chan struct{}, s.concurrency)

	// Initial load and schedule.
	if err := s.scheduleAll(ctx, sem); err != nil {
		s.logger.Error("initial schedule failed", zap.Error(err))
	}

	// Reload services periodically to pick up changes.
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			s.stopAllTimers()
			return ctx.Err()
		case <-ticker.C:
			if err := s.scheduleAll(ctx, sem); err != nil {
				s.logger.Error("reschedule failed", zap.Error(err))
			}
		}
	}
}

func (s *HealthCheckScheduler) scheduleAll(ctx context.Context, sem chan struct{}) error {
	services, err := s.serviceRepo.ListAll(ctx)
	if err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	activeIDs := make(map[string]bool)
	for _, svc := range services {
		id := svc.ID.String()
		activeIDs[id] = true

		if _, exists := s.timers[id]; exists {
			continue // Already scheduled.
		}

		s.scheduleService(ctx, svc, sem)
	}

	// Cancel timers for removed services.
	for id, timer := range s.timers {
		if !activeIDs[id] {
			timer.Stop()
			delete(s.timers, id)
		}
	}

	return nil
}

func (s *HealthCheckScheduler) scheduleService(ctx context.Context, svc entity.Service, sem chan struct{}) {
	interval := time.Duration(svc.PollIntervalMinutes) * time.Minute
	id := svc.ID.String()

	var run func()
	run = func() {
		select {
		case <-ctx.Done():
			return
		case sem <- struct{}{}:
		}

		go func() {
			defer func() { <-sem }()

			if _, err := s.hcUseCase.Execute(ctx, &svc); err != nil {
				s.logger.Error("health check failed",
					zap.String("service", svc.Name),
					zap.Error(err),
				)
			}

			s.mu.Lock()
			if ctx.Err() == nil {
				s.timers[id] = time.AfterFunc(interval, run)
			}
			s.mu.Unlock()
		}()
	}

	// Run first check immediately then schedule recurring.
	s.timers[id] = time.AfterFunc(0, run)
}

func (s *HealthCheckScheduler) stopAllTimers() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, timer := range s.timers {
		timer.Stop()
		delete(s.timers, id)
	}
}

// CertCheckScheduler periodically checks TLS certificates for all domains.
type CertCheckScheduler struct {
	domainRepo port.DomainRepository
	certUseCase *application.CertCheckUseCase
	logger     *zap.Logger
	interval   time.Duration
}

func NewCertCheckScheduler(
	domainRepo port.DomainRepository,
	certUseCase *application.CertCheckUseCase,
	logger *zap.Logger,
	interval time.Duration,
) *CertCheckScheduler {
	if interval == 0 {
		interval = 6 * time.Hour
	}
	return &CertCheckScheduler{
		domainRepo:  domainRepo,
		certUseCase: certUseCase,
		logger:      logger,
		interval:    interval,
	}
}

func (s *CertCheckScheduler) Start(ctx context.Context) error {
	// Run once immediately.
	s.checkAll(ctx)

	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			s.checkAll(ctx)
		}
	}
}

func (s *CertCheckScheduler) checkAll(ctx context.Context) {
	domains, _, err := s.domainRepo.List(ctx, 10000, 0)
	if err != nil {
		s.logger.Error("list domains for cert check", zap.Error(err))
		return
	}

	for _, d := range domains {
		d := d
		if _, err := s.certUseCase.Execute(ctx, &d); err != nil {
			s.logger.Error("cert check failed",
				zap.String("domain", d.Domain),
				zap.Error(err),
			)
		}
	}
}

// DataRetentionJob deletes old health check data.
type DataRetentionJob struct {
	healthCheckRepo port.HealthCheckRepository
	retentionDays   int
	logger          *zap.Logger
}

func NewDataRetentionJob(
	healthCheckRepo port.HealthCheckRepository,
	retentionDays int,
	logger *zap.Logger,
) *DataRetentionJob {
	return &DataRetentionJob{
		healthCheckRepo: healthCheckRepo,
		retentionDays:   retentionDays,
		logger:          logger,
	}
}

func (j *DataRetentionJob) Start(ctx context.Context) error {
	// Run once immediately.
	j.cleanup(ctx)

	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			j.cleanup(ctx)
		}
	}
}

func (j *DataRetentionJob) cleanup(ctx context.Context) {
	deleted, err := j.healthCheckRepo.DeleteOlderThan(ctx, j.retentionDays)
	if err != nil {
		j.logger.Error("data retention cleanup failed", zap.Error(err))
		return
	}
	if deleted > 0 {
		j.logger.Info("data retention cleanup completed",
			zap.Int64("deleted_records", deleted),
			zap.Int("retention_days", j.retentionDays),
		)
	}
}
