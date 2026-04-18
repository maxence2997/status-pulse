package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func TestRequireAdmin_AllowsAdmin(t *testing.T) {
	isAdmin := func(email string) bool { return email == "admin@example.com" }

	w := httptest.NewRecorder()
	c, r := gin.CreateTestContext(w)

	r.Use(func(c *gin.Context) {
		c.Set("user_email", "admin@example.com")
		c.Next()
	})
	r.Use(RequireAdmin(isAdmin))
	r.GET("/admin", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	c.Request = httptest.NewRequest(http.MethodGet, "/admin", nil)
	r.ServeHTTP(w, c.Request)

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", w.Code)
	}
}

func TestRequireAdmin_BlocksNonAdmin(t *testing.T) {
	isAdmin := func(email string) bool { return email == "admin@example.com" }

	w := httptest.NewRecorder()
	c, r := gin.CreateTestContext(w)

	r.Use(func(c *gin.Context) {
		c.Set("user_email", "regular@example.com")
		c.Next()
	})
	r.Use(RequireAdmin(isAdmin))
	r.GET("/admin", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	c.Request = httptest.NewRequest(http.MethodGet, "/admin", nil)
	r.ServeHTTP(w, c.Request)

	if w.Code != http.StatusForbidden {
		t.Errorf("status = %d, want 403", w.Code)
	}

	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp["error"] != "admin access required" {
		t.Errorf("error = %q, want 'admin access required'", resp["error"])
	}
}

func TestRequireAdmin_NoEmail_Returns401(t *testing.T) {
	isAdmin := func(email string) bool { return false }

	w := httptest.NewRecorder()
	c, r := gin.CreateTestContext(w)

	// No user_email set in context.
	r.Use(RequireAdmin(isAdmin))
	r.GET("/admin", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	c.Request = httptest.NewRequest(http.MethodGet, "/admin", nil)
	r.ServeHTTP(w, c.Request)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", w.Code)
	}
}
