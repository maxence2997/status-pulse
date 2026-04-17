package handler

import (
	"net/http"
	"path/filepath"
	"strings"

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

func (h *ImportHandler) ImportServices(w http.ResponseWriter, r *http.Request) {
	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "file is required")
		return
	}
	defer file.Close()

	email := middleware.UserEmailFromContext(r.Context())
	ext := strings.ToLower(filepath.Ext(header.Filename))

	var result *application.ImportResult
	switch ext {
	case ".csv":
		result, err = h.importUC.ImportServicesCSV(r.Context(), file, email)
	case ".json":
		result, err = h.importUC.ImportServicesJSON(r.Context(), file, email)
	default:
		writeError(w, http.StatusBadRequest, "unsupported file format (use .csv or .json)")
		return
	}

	if err != nil {
		h.logger.Error("import services", zap.Error(err))
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *ImportHandler) ImportDomains(w http.ResponseWriter, r *http.Request) {
	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "file is required")
		return
	}
	defer file.Close()

	email := middleware.UserEmailFromContext(r.Context())
	ext := strings.ToLower(filepath.Ext(header.Filename))

	var result *application.ImportResult
	switch ext {
	case ".csv":
		result, err = h.importUC.ImportDomainsCSV(r.Context(), file, email)
	case ".json":
		result, err = h.importUC.ImportDomainsJSON(r.Context(), file, email)
	default:
		writeError(w, http.StatusBadRequest, "unsupported file format (use .csv or .json)")
		return
	}

	if err != nil {
		h.logger.Error("import domains", zap.Error(err))
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}
