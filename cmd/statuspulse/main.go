package main

import (
	"context"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"

	statuspulse "github.com/maxence2997/status-pulse"
	"github.com/maxence2997/status-pulse/internal/application"

	spahttp "github.com/maxence2997/status-pulse/internal/adapter/http"
	"github.com/maxence2997/status-pulse/internal/adapter/http/handler"
	"github.com/maxence2997/status-pulse/internal/adapter/http/middleware"

	"github.com/maxence2997/status-pulse/internal/infrastructure/config"
	"github.com/maxence2997/status-pulse/internal/infrastructure/healthcheck"
	"github.com/maxence2997/status-pulse/internal/infrastructure/notification"
	"github.com/maxence2997/status-pulse/internal/infrastructure/postgres"
	tlscheck "github.com/maxence2997/status-pulse/internal/infrastructure/tls"
	"github.com/maxence2997/status-pulse/internal/infrastructure/worker"
)

func main() {
	logger, err := zap.NewProduction()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer logger.Sync()

	// Load config.
	cfg, err := config.Load()
	if err != nil {
		logger.Fatal("failed to load config", zap.Error(err))
	}

	// Set Gin to release mode in production.
	gin.SetMode(gin.ReleaseMode)

	// Run migrations.
	if err := postgres.RunMigrations(cfg.DatabaseURL); err != nil {
		logger.Fatal("failed to run migrations", zap.Error(err))
	}
	logger.Info("migrations completed")

	// Database pool.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := postgres.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Fatal("failed to create database pool", zap.Error(err))
	}
	defer pool.Close()

	// Repositories.
	domainRepo := postgres.NewDomainRepository(pool)
	certCheckRepo := postgres.NewDomainCertCheckRepository(pool)
	certNotifRepo := postgres.NewDomainCertNotificationRepository(pool)
	serviceRepo := postgres.NewServiceRepository(pool)
	hcRepo := postgres.NewHealthCheckRepository(pool)
	incidentRepo := postgres.NewIncidentRepository(pool)
	incidentUpdateRepo := postgres.NewIncidentUpdateRepository(pool)
	subRepo := postgres.NewNotificationSubscriptionRepository(pool)
	auditRepo := postgres.NewAuditLogRepository(pool)
	adminRepo := postgres.NewAdminRepository(pool, cfg.AdminEmails)

	// Bootstrap admin emails from config into the admins table.
	if err := adminRepo.Bootstrap(ctx); err != nil {
		logger.Fatal("failed to bootstrap admin emails", zap.Error(err))
	}
	logger.Info("admin emails bootstrapped", zap.Int("count", len(cfg.AdminEmails)))

	// Infrastructure adapters.
	notifier := notification.NewLogNotifier(logger)
	certChecker := tlscheck.NewChecker(10 * time.Second)
	httpClient := &http.Client{Timeout: 10 * time.Second}
	hcChecker := healthcheck.NewChecker(httpClient)

	// Use cases.
	domainUC := application.NewDomainUseCase(domainRepo, certCheckRepo, auditRepo, logger)
	serviceUC := application.NewServiceUseCase(serviceRepo, domainRepo, hcRepo, auditRepo, logger)
	hcUC := application.NewHealthCheckUseCase(hcChecker, hcRepo, subRepo, notifier, logger)
	certUC := application.NewCertCheckUseCase(certChecker, certCheckRepo, certNotifRepo, subRepo, notifier, logger)
	incidentUC := application.NewIncidentUseCase(incidentRepo, incidentUpdateRepo, subRepo, notifier, logger)
	subUC := application.NewSubscriptionUseCase(subRepo)
	importUC := application.NewImportUseCase(serviceUC, domainRepo, auditRepo, logger)
	auditUC := application.NewAuditUseCase(auditRepo)

	// HTTP handlers.
	authCfg := middleware.AuthConfig{
		JWTSecret:     cfg.JWTSecret,
		AllowedEmails: cfg.AllowedEmails,
		AdminEmails:   cfg.AdminEmails,
	}

	// Admin check function used by middleware and auth handler.
	isAdmin := func(email string) bool {
		ok, err := adminRepo.IsAdmin(ctx, email)
		if err != nil {
			logger.Error("admin check failed", zap.String("email", email), zap.Error(err))
			return false
		}
		return ok
	}

	baseURL := cfg.BaseURL
	if baseURL == "" {
		baseURL = fmt.Sprintf("http://localhost:%s", cfg.Port)
	}
	redirectURL := baseURL + "/api/auth/google/callback"
	authHandler := handler.NewAuthHandler(
		cfg.GoogleClientID, cfg.GoogleClientSecret, redirectURL,
		cfg.JWTSecret, cfg.AdminEmails, cfg.AllowedEmails, isAdmin, logger,
	)

	engine := spahttp.NewRouter(spahttp.RouterDeps{
		DomainHandler:       handler.NewDomainHandler(domainUC, certChecker, logger),
		ServiceHandler:      handler.NewServiceHandler(serviceUC, hcChecker, logger),
		IncidentHandler:     handler.NewIncidentHandler(incidentUC, logger),
		SubscriptionHandler: handler.NewSubscriptionHandler(subUC, logger),
		ImportHandler:       handler.NewImportHandler(importUC, logger),
		AuditHandler:        handler.NewAuditHandler(auditUC, logger),
		AuthHandler:         authHandler,
		AuthConfig:          authCfg,
		IsAdmin:             isAdmin,
	})

	// Serve embedded SPA frontend (fallback for non-API routes).
	webFS, err := fs.Sub(statuspulse.WebAssets, "web/dist")
	if err != nil {
		logger.Fatal("failed to create sub filesystem for web assets", zap.Error(err))
	}

	spahttp.SetupSPAHandler(engine, webFS)

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      engine,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Background workers.
	hcScheduler := worker.NewHealthCheckScheduler(serviceRepo, hcUC, logger, 10)
	certScheduler := worker.NewCertCheckScheduler(domainRepo, certUC, logger, 6*time.Hour)
	retentionJob := worker.NewDataRetentionJob(hcRepo, cfg.DataRetentionDays, logger)

	g, gCtx := errgroup.WithContext(ctx)

	// Start HTTP server.
	g.Go(func() error {
		logger.Info("server starting", zap.String("port", cfg.Port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			return fmt.Errorf("server: %w", err)
		}
		return nil
	})

	// Graceful shutdown.
	g.Go(func() error {
		<-gCtx.Done()
		logger.Info("shutting down server")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	})

	// Background workers.
	g.Go(func() error { return hcScheduler.Start(gCtx) })
	g.Go(func() error { return certScheduler.Start(gCtx) })
	g.Go(func() error { return retentionJob.Start(gCtx) })

	if err := g.Wait(); err != nil && err != context.Canceled {
		logger.Error("shutdown error", zap.Error(err))
	}

	logger.Info("server stopped")
}
