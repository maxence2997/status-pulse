package http

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/maxence2997/status-pulse/internal/adapter/http/handler"
	"github.com/maxence2997/status-pulse/internal/adapter/http/middleware"
)

// RouterDeps holds all handler dependencies for route registration.
type RouterDeps struct {
	DomainHandler       *handler.DomainHandler
	ServiceHandler      *handler.ServiceHandler
	IncidentHandler     *handler.IncidentHandler
	SubscriptionHandler *handler.SubscriptionHandler
	ImportHandler       *handler.ImportHandler
	AuditHandler        *handler.AuditHandler
	AuthHandler         *handler.AuthHandler
	AuthConfig          middleware.AuthConfig
	IsAdmin             middleware.AdminChecker
}

// NewRouter creates a gin.Engine with all API routes registered.
func NewRouter(deps RouterDeps) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())

	// Health check.
	r.GET("/healthz", func(c *gin.Context) {
		c.String(http.StatusOK, "ok")
	})

	// Auth routes (no auth required).
	r.GET("/api/auth/google", deps.AuthHandler.HandleLogin)
	r.GET("/api/auth/google/callback", deps.AuthHandler.HandleCallback)
	r.POST("/api/auth/logout", deps.AuthHandler.HandleLogout)

	// Auth route requiring authentication.
	authMe := r.Group("/api/auth", middleware.RequireAuth(deps.AuthConfig))
	authMe.GET("/me", deps.AuthHandler.HandleMe)

	// Public read routes.
	r.GET("/api/domains", deps.DomainHandler.List)
	r.GET("/api/domains/:id", deps.DomainHandler.GetByID)
	r.GET("/api/domains/:id/cert-checks", deps.DomainHandler.GetCertChecks)
	r.GET("/api/domains/:id/cert-detail", deps.DomainHandler.GetCertDetail)

	r.GET("/api/services/categories", deps.ServiceHandler.ListCategories)
	r.GET("/api/services", deps.ServiceHandler.List)
	r.GET("/api/services/:id", deps.ServiceHandler.GetByID)
	r.GET("/api/services/:id/health-checks", deps.ServiceHandler.GetHealthChecks)

	r.GET("/api/incidents", deps.IncidentHandler.ListActive)
	r.GET("/api/incidents/:id", deps.IncidentHandler.GetByID)

	// Admin-only routes (require auth + admin).
	admin := r.Group("/api", middleware.RequireAuth(deps.AuthConfig), middleware.RequireAdmin(deps.IsAdmin))
	{
		// Domains.
		admin.POST("/domains/check", deps.DomainHandler.Check)
		admin.POST("/domains", deps.DomainHandler.Create)
		admin.PUT("/domains/:id", deps.DomainHandler.Update)
		admin.DELETE("/domains/:id", deps.DomainHandler.Delete)

		// Services.
		admin.POST("/services/check", deps.ServiceHandler.Check)
		admin.POST("/services", deps.ServiceHandler.Create)
		admin.PUT("/services/:id", deps.ServiceHandler.Update)
		admin.DELETE("/services/:id", deps.ServiceHandler.Delete)

		// Incidents.
		admin.POST("/incidents", deps.IncidentHandler.Create)
		admin.POST("/incidents/:id/updates", deps.IncidentHandler.AddUpdate)

		// Import.
		admin.POST("/import/services", deps.ImportHandler.ImportServices)
		admin.POST("/import/domains", deps.ImportHandler.ImportDomains)

		// Audit.
		admin.GET("/audit-logs", deps.AuditHandler.List)
	}

	// Auth-only routes (any logged-in user).
	auth := r.Group("/api", middleware.RequireAuth(deps.AuthConfig))
	{
		// Subscriptions.
		auth.GET("/subscriptions", deps.SubscriptionHandler.List)
		auth.POST("/subscriptions", deps.SubscriptionHandler.Create)
		auth.DELETE("/subscriptions/:id", deps.SubscriptionHandler.Delete)
	}

	return r
}
