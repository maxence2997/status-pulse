package main

import "github.com/maxence2997/status-pulse/internal/domain/entity"

// ─── Edit the fixtures below to customise `make seed` data ───

// ─── Services ────────────────────────────────────────────────────────────────

type ServiceFixture struct {
	Name     string
	Category string
	Domain   string
	Interval int // poll interval in minutes

	// SubscribeEmails lists emails that will be subscribed to this service.
	SubscribeEmails []string

	// HealthProfile controls the distribution of health check statuses.
	// Each entry is picked randomly; repeat a status to increase its weight.
	// nil defaults to DefaultHealthProfile.
	HealthProfile []entity.ServiceStatus

	// Dependencies injected into the deep health response.
	Dependencies []entity.DependencyStatus

	// APIMetrics injected into the deep health response (optional).
	APIMetrics *entity.APIMetrics
}

// DefaultHealthProfile is 80% healthy, 10% degraded, 10% need_verify.
var DefaultHealthProfile = []entity.ServiceStatus{
	entity.StatusHealthy, entity.StatusHealthy, entity.StatusHealthy, entity.StatusHealthy,
	entity.StatusHealthy, entity.StatusHealthy, entity.StatusHealthy, entity.StatusHealthy,
	entity.StatusDegraded,
	entity.StatusNeedVerify,
}

// Services is the list of services to seed. Edit freely.
var Services = []ServiceFixture{
	{
		Name: "Order Service", Category: "backend", Domain: "order.example.com", Interval: 5,
		SubscribeEmails: []string{"team@example.com"},
		Dependencies: []entity.DependencyStatus{
			{Name: "postgresql", Type: "database", Status: "healthy"},
			{Name: "redis", Type: "cache", Status: "healthy"},
			{Name: "payment-service", Type: "service", Status: "healthy"},
		},
		APIMetrics: &entity.APIMetrics{
			Endpoints: []entity.EndpointMetric{
				{Path: "POST /api/orders", Total: 1200, Status2xx: 1150, Status4xx: 40, Status5xx: 10},
				{Path: "GET /api/orders/:id", Total: 3400, Status2xx: 3380, Status4xx: 20, Status5xx: 0},
			},
		},
	},
	{
		Name: "Payment Service", Category: "backend", Domain: "payment.example.com", Interval: 3,
		SubscribeEmails: []string{"payment@example.com"},
		// Deliberately unhealthy profile to show variety.
		HealthProfile: []entity.ServiceStatus{
			entity.StatusHealthy, entity.StatusHealthy, entity.StatusHealthy,
			entity.StatusHealthy, entity.StatusHealthy,
			entity.StatusDegraded, entity.StatusDegraded,
			entity.StatusUnhealthy,
			entity.StatusNeedVerify, entity.StatusNeedVerify,
		},
		Dependencies: []entity.DependencyStatus{
			{Name: "postgresql", Type: "database", Status: "healthy"},
			{Name: "stripe-api", Type: "service", Status: "degraded", Message: "elevated latency p99=2.3s"},
		},
		APIMetrics: &entity.APIMetrics{
			Endpoints: []entity.EndpointMetric{
				{Path: "POST /api/payments", Total: 800, Status2xx: 680, Status4xx: 20, Status5xx: 100},
				{Path: "POST /api/refunds", Total: 150, Status2xx: 145, Status4xx: 3, Status5xx: 2},
			},
		},
	},
	{
		Name: "User Service", Category: "backend", Domain: "user.example.com", Interval: 5,
		SubscribeEmails: []string{"team@example.com"},
		Dependencies: []entity.DependencyStatus{
			{Name: "postgresql", Type: "database", Status: "healthy"},
			{Name: "redis", Type: "cache", Status: "healthy"},
		},
	},
	{
		Name: "Notification Service", Category: "backend", Domain: "notify.example.com", Interval: 10,
		SubscribeEmails: []string{"team@example.com"},
		Dependencies: []entity.DependencyStatus{
			{Name: "rabbitmq", Type: "queue", Status: "healthy"},
			{Name: "smtp-relay", Type: "service", Status: "healthy"},
		},
	},
	{
		Name: "Inventory Service", Category: "backend", Domain: "inventory.example.com", Interval: 5,
		SubscribeEmails: []string{"warehouse@example.com"},
		// All healthy.
		HealthProfile: []entity.ServiceStatus{
			entity.StatusHealthy, entity.StatusHealthy, entity.StatusHealthy,
			entity.StatusHealthy, entity.StatusHealthy, entity.StatusHealthy,
			entity.StatusHealthy, entity.StatusHealthy, entity.StatusHealthy,
			entity.StatusHealthy,
		},
		Dependencies: []entity.DependencyStatus{
			{Name: "postgresql", Type: "database", Status: "healthy"},
			{Name: "s3", Type: "storage", Status: "healthy"},
		},
	},
	{
		Name: "Search Service", Category: "backend", Domain: "search.example.com", Interval: 5,
		SubscribeEmails: []string{"team@example.com"},
		Dependencies: []entity.DependencyStatus{
			{Name: "elasticsearch", Type: "database", Status: "healthy"},
			{Name: "redis", Type: "cache", Status: "healthy"},
		},
	},
	{
		Name: "Web App", Category: "frontend", Domain: "app.example.com", Interval: 5,
		SubscribeEmails: []string{"frontend@example.com"},
		Dependencies: []entity.DependencyStatus{
			{Name: "api-gateway", Type: "service", Status: "healthy"},
			{Name: "cdn", Type: "service", Status: "healthy"},
		},
	},
	{
		Name: "Admin Dashboard", Category: "frontend", Domain: "admin.example.com", Interval: 10,
		SubscribeEmails: []string{"admin@example.com"},
		Dependencies: []entity.DependencyStatus{
			{Name: "api-gateway", Type: "service", Status: "healthy"},
		},
	},
	{
		Name: "Mobile BFF", Category: "api-gateway", Domain: "mobile-api.example.com", Interval: 3,
		SubscribeEmails: []string{"mobile@example.com"},
		Dependencies: []entity.DependencyStatus{
			{Name: "user-service", Type: "service", Status: "healthy"},
			{Name: "order-service", Type: "service", Status: "healthy"},
			{Name: "redis", Type: "cache", Status: "healthy"},
		},
		APIMetrics: &entity.APIMetrics{
			Endpoints: []entity.EndpointMetric{
				{Path: "GET /api/v2/feed", Total: 5000, Status2xx: 4950, Status4xx: 45, Status5xx: 5},
				{Path: "POST /api/v2/actions", Total: 1200, Status2xx: 1190, Status4xx: 8, Status5xx: 2},
			},
		},
	},
}

// ─── Domains ─────────────────────────────────────────────────────────────────

type DomainFixture struct {
	Domain string
	// SubscribeEmails lists emails that will be subscribed to this domain.
	SubscribeEmails []string
	// CertExpiryDays controls how many days until cert "expires" in seed data.
	// 0 means random pick from DefaultCertExpiryDays.
	CertExpiryDays int
}

var DefaultCertExpiryDays = []int{90, 60, 45, 20, 10, 5, 2}

// ExtraDomains are domains not auto-created by services. Edit freely.
var ExtraDomains = []DomainFixture{
	{Domain: "api.example.com", SubscribeEmails: []string{"ops@example.com"}, CertExpiryDays: 15},
	{Domain: "cdn.example.com", SubscribeEmails: []string{"ops@example.com"}, CertExpiryDays: 90},
	{Domain: "auth.example.com", SubscribeEmails: []string{"security@example.com"}, CertExpiryDays: 3},
	{Domain: "staging.example.com", SubscribeEmails: []string{"dev@example.com"}, CertExpiryDays: 45},
}

// ─── Incidents ───────────────────────────────────────────────────────────────

type IncidentFixture struct {
	Title       string
	Description string
	CreatedBy   string
	// ServiceIndex references Services[] by index. -1 = no service linked.
	ServiceIndices []int
	Updates        []IncidentUpdateFixture
}

type IncidentUpdateFixture struct {
	Status    entity.IncidentStatus
	Message   string
	CreatedBy string
}

// Incidents to seed. Edit freely.
var Incidents = []IncidentFixture{
	{
		Title:          "Elevated 5XX errors on Payment Service",
		Description:    "Payment service returning intermittent 503 errors since 14:30 UTC. Stripe API experiencing elevated latency.",
		CreatedBy:      "admin@example.com",
		ServiceIndices: []int{1}, // Payment Service
		Updates: []IncidentUpdateFixture{
			{Status: entity.IncidentIdentified, Message: "Root cause identified: downstream Stripe API timeout. Increased client timeout to 10s as interim fix.", CreatedBy: "admin@example.com"},
		},
	},
	{
		Title:          "CDN cache purge causing increased origin load",
		Description:    "Scheduled CDN cache purge at 10:00 UTC caused a thundering herd on origin servers. CPU spiked to 95%.",
		CreatedBy:      "ops@example.com",
		ServiceIndices: []int{6}, // Web App
		Updates: []IncidentUpdateFixture{
			{Status: entity.IncidentIdentified, Message: "Origin auto-scaling kicked in. Load returning to normal.", CreatedBy: "ops@example.com"},
			{Status: entity.IncidentMonitoring, Message: "Load normalised. Monitoring for 30 more minutes.", CreatedBy: "ops@example.com"},
		},
	},
}

// ─── Health check count ──────────────────────────────────────────────────────

// HealthChecksPerService controls how many historical health checks to generate per service.
const HealthChecksPerService = 90
