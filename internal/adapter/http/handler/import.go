package handler

import (
	"net/http"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/maxence-charriere/status-pulse/internal/adapter/http/middleware"
	"github.com/maxence-charriere/status-pulse/internal/application"
)

type ImportHandler struct {
	importUC *application.ImportUseCase
	logger   *zap.Logger
}

func NewImportHandler(importUC *application.ImportUseCase, logger *zap.Logger) *ImportHandler {
	return &ImportHandler{importUC: importUC, logger: logger}
}

func (h *ImportHandler) ImportServices(c *gin.Context) {
	header, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file is required"})
		return
	}

	file, err := header.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to open file"})
		return
	}
	defer file.Close()

	email := middleware.UserEmailFromContext(c)
	ext := strings.ToLower(filepath.Ext(header.Filename))

	var result *application.ImportResult
	switch ext {
	case ".csv":
		result, err = h.importUC.ImportServicesCSV(c.Request.Context(), file, email)
	case ".json":
		result, err = h.importUC.ImportServicesJSON(c.Request.Context(), file, email)
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "unsupported file format (use .csv or .json)"})
		return
	}

	if err != nil {
		h.logger.Error("import services", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *ImportHandler) ImportDomains(c *gin.Context) {
	header, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file is required"})
		return
	}

	file, err := header.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to open file"})
		return
	}
	defer file.Close()

	email := middleware.UserEmailFromContext(c)
	ext := strings.ToLower(filepath.Ext(header.Filename))

	var result *application.ImportResult
	switch ext {
	case ".csv":
		result, err = h.importUC.ImportDomainsCSV(c.Request.Context(), file, email)
	case ".json":
		result, err = h.importUC.ImportDomainsJSON(c.Request.Context(), file, email)
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "unsupported file format (use .csv or .json)"})
		return
	}

	if err != nil {
		h.logger.Error("import domains", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}
