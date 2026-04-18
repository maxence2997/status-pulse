package http

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func setupSPARouter() (*gin.Engine, fstest.MapFS) {
	assets := fstest.MapFS{
		"index.html":         {Data: []byte("<html>SPA</html>")},
		"assets/app.js":      {Data: []byte("console.log('app')")},
		"assets/style.css":   {Data: []byte("body{}")},
		"favicon.ico":        {Data: []byte("icon")},
	}

	r := gin.New()
	SetupSPAHandler(r, assets)
	return r, assets
}

func TestSPA_ExistingFileServed(t *testing.T) {
	r, _ := setupSPARouter()

	tests := []struct {
		path       string
		wantBody   string
	}{
		// Note: /index.html is intentionally excluded because Go's http.FileServer
		// redirects /index.html to / with a 301. The root path test covers index.html serving.
		{"/assets/app.js", "console.log('app')"},
		{"/assets/style.css", "body{}"},
		{"/favicon.ico", "icon"},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != http.StatusOK {
				t.Errorf("status = %d, want 200", w.Code)
			}
			body, _ := io.ReadAll(w.Result().Body)
			if string(body) != tt.wantBody {
				t.Errorf("body = %q, want %q", string(body), tt.wantBody)
			}
		})
	}
}

func TestSPA_MissingPathFallsBackToIndex(t *testing.T) {
	r, _ := setupSPARouter()

	paths := []string{
		"/dashboard",
		"/services/123",
		"/settings/notifications",
		"/nonexistent",
	}

	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, path, nil)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != http.StatusOK {
				t.Errorf("status = %d, want 200", w.Code)
			}
			body, _ := io.ReadAll(w.Result().Body)
			if string(body) != "<html>SPA</html>" {
				t.Errorf("body = %q, want index.html content", string(body))
			}
		})
	}
}

func TestSPA_RootServesIndex(t *testing.T) {
	r, _ := setupSPARouter()

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", w.Code)
	}
	body, _ := io.ReadAll(w.Result().Body)
	if string(body) != "<html>SPA</html>" {
		t.Errorf("body = %q, want index.html content", string(body))
	}
}
