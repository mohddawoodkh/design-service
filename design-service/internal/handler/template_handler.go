package handler

import (
	"encoding/json"
	"net/http"

	"design-service/internal/models"
	"design-service/internal/service"
)

// TemplateHandler handles HTTP requests for templates
type TemplateHandler struct {
	templateService *service.TemplateService
}

// NewTemplateHandler creates a new template handler
func NewTemplateHandler(templateService *service.TemplateService) *TemplateHandler {
	return &TemplateHandler{
		templateService: templateService,
	}
}

// CreateTemplate handles POST /templates
func (h *TemplateHandler) CreateTemplate(w http.ResponseWriter, r *http.Request) {
	var req models.CreateTemplateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	template, err := h.templateService.CreateTemplate(r.Context(), &req)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to create template", err)
		return
	}

	respondJSON(w, http.StatusCreated, template)
}

// GetTemplate handles GET /templates/{id}
func (h *TemplateHandler) GetTemplate(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "id")
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid template ID", err)
		return
	}

	template, err := h.templateService.GetTemplate(r.Context(), id)
	if err != nil {
		respondError(w, http.StatusNotFound, "Template not found", err)
		return
	}

	respondJSON(w, http.StatusOK, template)
}

// ListTemplates handles GET /templates
func (h *TemplateHandler) ListTemplates(w http.ResponseWriter, r *http.Request) {
	category := r.URL.Query().Get("category")
	pagination := parsePagination(r)

	response, err := h.templateService.ListTemplates(r.Context(), category, pagination)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to list templates", err)
		return
	}

	respondJSON(w, http.StatusOK, response)
}
