package middleware

import (
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// UserEmailFromContext extracts the authenticated user's email from the Gin context.
func UserEmailFromContext(c *gin.Context) string {
	return c.GetString("user_email")
}

// AuthConfig holds authentication configuration.
type AuthConfig struct {
	JWTSecret     string
	AllowedEmails []string
	AdminEmails   []string
}

// RequireAuth middleware checks for a valid JWT and sets the user email in context.
// Returns 401 if no valid token is found.
func RequireAuth(cfg AuthConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		email, err := extractEmail(c.Request, cfg.JWTSecret)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}

		c.Set("user_email", email)
		c.Next()
	}
}

// AdminChecker is a function that checks if an email belongs to an admin.
type AdminChecker func(email string) bool

// RequireAdmin middleware checks that the authenticated user is an admin.
// Must be used after RequireAuth (expects user_email in context).
func RequireAdmin(isAdmin AdminChecker) gin.HandlerFunc {
	return func(c *gin.Context) {
		email := UserEmailFromContext(c)
		if email == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		if !isAdmin(email) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "admin access required"})
			return
		}
		c.Next()
	}
}

// OptionalAuth sets user email in context if a valid token exists,
// but does not block the request if not.
func OptionalAuth(cfg AuthConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		email, err := extractEmail(c.Request, cfg.JWTSecret)
		if err == nil && email != "" {
			c.Set("user_email", email)
		}
		c.Next()
	}
}

func extractEmail(r *http.Request, jwtSecret string) (string, error) {
	// Try Authorization header first.
	auth := r.Header.Get("Authorization")
	tokenStr := ""
	if strings.HasPrefix(auth, "Bearer ") {
		tokenStr = strings.TrimPrefix(auth, "Bearer ")
	}

	// Fall back to cookie.
	if tokenStr == "" {
		cookie, err := r.Cookie("token")
		if err != nil {
			return "", err
		}
		tokenStr = cookie.Value
	}

	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (any, error) {
		return []byte(jwtSecret), nil
	})
	if err != nil {
		return "", err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return "", jwt.ErrTokenMalformed
	}

	email, ok := claims["email"].(string)
	if !ok {
		return "", jwt.ErrTokenMalformed
	}

	return email, nil
}

// GenerateToken creates a JWT with the user's email.
func GenerateToken(email, secret string, expiry time.Duration) (string, error) {
	claims := jwt.MapClaims{
		"email": email,
		"exp":   time.Now().Add(expiry).Unix(),
		"iat":   time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// CheckAccess verifies if the given email is allowed based on the access control rules.
// Priority order:
//  1. Admin emails -> always allowed
//  2. Allowed emails empty -> allow all
//  3. Email matches any allowed pattern -> allowed
//  4. Otherwise -> denied
func CheckAccess(email string, adminEmails, allowedEmails []string) bool {
	// Admin bypass.
	for _, admin := range adminEmails {
		if strings.EqualFold(email, admin) {
			return true
		}
	}

	// No restrictions configured -> allow all.
	if len(allowedEmails) == 0 {
		return true
	}

	// Check against allowed patterns.
	for _, pattern := range allowedEmails {
		matched, err := filepath.Match(strings.ToLower(pattern), strings.ToLower(email))
		if err == nil && matched {
			return true
		}
	}

	return false
}
