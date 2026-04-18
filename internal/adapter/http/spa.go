package http

import (
	"io/fs"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// SetupSPAHandler configures the Gin engine to serve static files from the
// given filesystem and falls back to index.html for client-side routing.
// This should be called after all API routes are registered.
func SetupSPAHandler(r *gin.Engine, assets fs.FS) {
	fileServer := http.FileServer(http.FS(assets))

	r.NoRoute(func(c *gin.Context) {
		path := strings.TrimPrefix(c.Request.URL.Path, "/")
		if path == "" {
			path = "."
		}

		// Try to open the file. If it exists, serve it.
		f, err := assets.Open(path)
		if err == nil {
			f.Close()
			fileServer.ServeHTTP(c.Writer, c.Request)
			return
		}

		// File not found -- serve index.html for SPA routing.
		c.Request.URL.Path = "/"
		fileServer.ServeHTTP(c.Writer, c.Request)
	})
}
