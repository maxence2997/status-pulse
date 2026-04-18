package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"

	"github.com/maxence2997/status-pulse/internal/adapter/http/middleware"
)

type AuthHandler struct {
	oauthConfig   *oauth2.Config
	jwtSecret     string
	adminEmails   []string
	allowedEmails []string
	isAdmin       func(email string) bool
	logger        *zap.Logger
}

func NewAuthHandler(
	clientID, clientSecret, redirectURL string,
	jwtSecret string,
	adminEmails, allowedEmails []string,
	isAdmin func(email string) bool,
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
		isAdmin:       isAdmin,
		logger:        logger,
	}
}

func (h *AuthHandler) HandleLogin(c *gin.Context) {
	url := h.oauthConfig.AuthCodeURL("state")
	c.Redirect(http.StatusTemporaryRedirect, url)
}

func (h *AuthHandler) HandleCallback(c *gin.Context) {
	code := c.Query("code")
	if code == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing code"})
		return
	}

	token, err := h.oauthConfig.Exchange(c.Request.Context(), code)
	if err != nil {
		h.logger.Error("oauth exchange failed", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "authentication failed"})
		return
	}

	// Get user info from Google.
	client := h.oauthConfig.Client(c.Request.Context(), token)
	resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if err != nil {
		h.logger.Error("get user info failed", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get user info"})
		return
	}
	defer resp.Body.Close()

	var userInfo struct {
		Email string `json:"email"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&userInfo); err != nil {
		h.logger.Error("parse user info failed", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to parse user info"})
		return
	}

	// Check access control.
	if !middleware.CheckAccess(userInfo.Email, h.adminEmails, h.allowedEmails) {
		h.logger.Warn("access denied", zap.String("email", userInfo.Email))
		c.JSON(http.StatusForbidden, gin.H{"error": "access denied"})
		return
	}

	// Generate JWT.
	jwtToken, err := middleware.GenerateToken(userInfo.Email, h.jwtSecret, 24*time.Hour)
	if err != nil {
		h.logger.Error("generate token failed", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}

	// Set cookie and redirect to app.
	c.SetCookie("token", jwtToken, 86400, "/", "", false, true)
	c.Redirect(http.StatusTemporaryRedirect, "/")
}

func (h *AuthHandler) HandleMe(c *gin.Context) {
	email := middleware.UserEmailFromContext(c)
	if email == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"email":    email,
		"is_admin": h.isAdmin(email),
	})
}

func (h *AuthHandler) HandleLogout(c *gin.Context) {
	c.SetCookie("token", "", -1, "/", "", false, true)
	c.JSON(http.StatusOK, gin.H{"status": "logged out"})
}
