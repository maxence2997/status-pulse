package middleware

import (
	"context"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type contextKey string

const userEmailKey contextKey = "user_email"

// UserEmailFromContext extracts the authenticated user's email from the context.
func UserEmailFromContext(ctx context.Context) string {
	if v, ok := ctx.Value(userEmailKey).(string); ok {
		return v
	}
	return ""
}

// AuthConfig holds authentication configuration.
type AuthConfig struct {
	JWTSecret     string
	AllowedEmails []string
	AdminEmails   []string
}

// RequireAuth middleware checks for a valid JWT and sets the user email in context.
// Returns 401 if no valid token is found.
func RequireAuth(cfg AuthConfig) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			email, err := extractEmail(r, cfg.JWTSecret)
			if err != nil {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}

			ctx := context.WithValue(r.Context(), userEmailKey, email)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// OptionalAuth sets user email in context if a valid token exists,
// but does not block the request if not.
func OptionalAuth(cfg AuthConfig) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			email, err := extractEmail(r, cfg.JWTSecret)
			if err == nil && email != "" {
				ctx := context.WithValue(r.Context(), userEmailKey, email)
				r = r.WithContext(ctx)
			}
			next.ServeHTTP(w, r)
		})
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
//  1. Admin emails → always allowed
//  2. Allowed emails empty → allow all
//  3. Email matches any allowed pattern → allowed
//  4. Otherwise → denied
func CheckAccess(email string, adminEmails, allowedEmails []string) bool {
	// Admin bypass.
	for _, admin := range adminEmails {
		if strings.EqualFold(email, admin) {
			return true
		}
	}

	// No restrictions configured → allow all.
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
