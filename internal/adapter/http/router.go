package http

import (
	"net/http"

	"github.com/maxence-charriere/status-pulse/internal/adapter/http/handler"
	"github.com/maxence-charriere/status-pulse/internal/adapter/http/middleware"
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
}

// NewRouter creates an http.ServeMux with all API routes registered.
func NewRouter(deps RouterDeps) *http.ServeMux {
	mux := http.NewServeMux()

	requireAuth := middleware.RequireAuth(deps.AuthConfig)

	// Health check.
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	// Auth routes.
	mux.HandleFunc("GET /api/auth/google", deps.AuthHandler.HandleLogin)
	mux.HandleFunc("GET /api/auth/google/callback", deps.AuthHandler.HandleCallback)
	mux.Handle("GET /api/auth/me", requireAuth(http.HandlerFunc(deps.AuthHandler.HandleMe)))
	mux.HandleFunc("POST /api/auth/logout", deps.AuthHandler.HandleLogout)

	// Domain routes (public read, auth write).
	mux.HandleFunc("GET /api/domains", deps.DomainHandler.List)
	mux.HandleFunc("GET /api/domains/{id}", deps.DomainHandler.GetByID)
	mux.HandleFunc("GET /api/domains/{id}/cert-checks", deps.DomainHandler.GetCertChecks)
	mux.HandleFunc("GET /api/domains/{id}/cert-detail", deps.DomainHandler.GetCertDetail)
	mux.Handle("POST /api/domains", requireAuth(http.HandlerFunc(deps.DomainHandler.Create)))
	mux.Handle("PUT /api/domains/{id}", requireAuth(http.HandlerFunc(deps.DomainHandler.Update)))
	mux.Handle("DELETE /api/domains/{id}", requireAuth(http.HandlerFunc(deps.DomainHandler.Delete)))

	// Service routes (public read, auth write).
	mux.HandleFunc("GET /api/services", deps.ServiceHandler.List)
	mux.HandleFunc("GET /api/services/{id}", deps.ServiceHandler.GetByID)
	mux.HandleFunc("GET /api/services/{id}/health-checks", deps.ServiceHandler.GetHealthChecks)
	mux.Handle("POST /api/services", requireAuth(http.HandlerFunc(deps.ServiceHandler.Create)))
	mux.Handle("PUT /api/services/{id}", requireAuth(http.HandlerFunc(deps.ServiceHandler.Update)))
	mux.Handle("DELETE /api/services/{id}", requireAuth(http.HandlerFunc(deps.ServiceHandler.Delete)))

	// Incident routes (public read, auth write).
	mux.HandleFunc("GET /api/incidents", deps.IncidentHandler.ListActive)
	mux.HandleFunc("GET /api/incidents/{id}", deps.IncidentHandler.GetByID)
	mux.Handle("POST /api/incidents", requireAuth(http.HandlerFunc(deps.IncidentHandler.Create)))
	mux.Handle("POST /api/incidents/{id}/updates", requireAuth(http.HandlerFunc(deps.IncidentHandler.AddUpdate)))

	// Subscription routes (all auth required).
	mux.Handle("GET /api/subscriptions", requireAuth(http.HandlerFunc(deps.SubscriptionHandler.List)))
	mux.Handle("POST /api/subscriptions", requireAuth(http.HandlerFunc(deps.SubscriptionHandler.Create)))
	mux.Handle("DELETE /api/subscriptions/{id}", requireAuth(http.HandlerFunc(deps.SubscriptionHandler.Delete)))

	// Import routes (auth required).
	mux.Handle("POST /api/import/services", requireAuth(http.HandlerFunc(deps.ImportHandler.ImportServices)))
	mux.Handle("POST /api/import/domains", requireAuth(http.HandlerFunc(deps.ImportHandler.ImportDomains)))

	// Audit routes (auth required).
	mux.Handle("GET /api/audit-logs", requireAuth(http.HandlerFunc(deps.AuditHandler.List)))

	return mux
}
