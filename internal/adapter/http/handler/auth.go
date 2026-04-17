package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"go.uber.org/zap"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"

	"github.com/maxence-charriere/status-pulse/internal/adapter/http/middleware"
)

type AuthHandler struct {
	oauthConfig   *oauth2.Config
	jwtSecret     string
	adminEmails   []string
	allowedEmails []string
	logger        *zap.Logger
}

func NewAuthHandler(
	clientID, clientSecret, redirectURL string,
	jwtSecret string,
	adminEmails, allowedEmails []string,
	logger *zap.Logger,
) *AuthHandler {
	return &AuthHandler{
		oauthConfig: &oauth2.Config{
			ClientID:     clientID,
			ClientSecret: clientSecret,
			RedirectURL:  redirectURL,
			Scopes:       []string{"openid", "email", "profile"},
			Endpoint:     google.Endpoint,
		},
		jwtSecret:     jwtSecret,
		adminEmails:   adminEmails,
		allowedEmails: allowedEmails,
		logger:        logger,
	}
}

func (h *AuthHandler) HandleLogin(w http.ResponseWriter, r *http.Request) {
	url := h.oauthConfig.AuthCodeURL("state")
	http.Redirect(w, r, url, http.StatusTemporaryRedirect)
}

func (h *AuthHandler) HandleCallback(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	if code == "" {
		http.Error(w, "missing code", http.StatusBadRequest)
		return
	}

	token, err := h.oauthConfig.Exchange(r.Context(), code)
	if err != nil {
		h.logger.Error("oauth exchange failed", zap.Error(err))
		http.Error(w, "authentication failed", http.StatusInternalServerError)
		return
	}

	// Get user info from Google.
	client := h.oauthConfig.Client(r.Context(), token)
	resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if err != nil {
		h.logger.Error("get user info failed", zap.Error(err))
		http.Error(w, "failed to get user info", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	var userInfo struct {
		Email string `json:"email"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&userInfo); err != nil {
		h.logger.Error("parse user info failed", zap.Error(err))
		http.Error(w, "failed to parse user info", http.StatusInternalServerError)
		return
	}

	// Check access control.
	if !middleware.CheckAccess(userInfo.Email, h.adminEmails, h.allowedEmails) {
		h.logger.Warn("access denied", zap.String("email", userInfo.Email))
		http.Error(w, "access denied", http.StatusForbidden)
		return
	}

	// Generate JWT.
	jwtToken, err := middleware.GenerateToken(userInfo.Email, h.jwtSecret, 24*time.Hour)
	if err != nil {
		h.logger.Error("generate token failed", zap.Error(err))
		http.Error(w, "failed to generate token", http.StatusInternalServerError)
		return
	}

	// Set cookie and redirect to app.
	http.SetCookie(w, &http.Cookie{
		Name:     "token",
		Value:    jwtToken,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   86400,
	})

	http.Redirect(w, r, "/", http.StatusTemporaryRedirect)
}

func (h *AuthHandler) HandleMe(w http.ResponseWriter, r *http.Request) {
	email := middleware.UserEmailFromContext(r.Context())
	if email == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"email": email})
}

func (h *AuthHandler) HandleLogout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     "token",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		MaxAge:   -1,
	})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "logged out"})
}
