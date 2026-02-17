package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"design-service/internal/models"
	"design-service/internal/service"

	"github.com/google/uuid"
)

// DesignHandler handles HTTP requests for designs
type DesignHandler struct {
	designService *service.DesignService
}

// NewDesignHandler creates a new design handler
func NewDesignHandler(designService *service.DesignService) *DesignHandler {
	return &DesignHandler{
		designService: designService,
	}
}

// CreateDesign handles POST /designs
func (h *DesignHandler) CreateDesign(w http.ResponseWriter, r *http.Request) {
	var req models.CreateDesignRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	design, err := h.designService.CreateDesign(r.Context(), &req)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to create design", err)
		return
	}

	respondJSON(w, http.StatusCreated, design)
}

// GetDesign handles GET /designs/{id}
func (h *DesignHandler) GetDesign(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "id")
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid design ID", err)
		return
	}

	design, err := h.designService.GetDesign(r.Context(), id)
	if err != nil {
		respondError(w, http.StatusNotFound, "Design not found", err)
		return
	}

	respondJSON(w, http.StatusOK, design)
}

// UpdateDesign handles PUT /designs/{id}
func (h *DesignHandler) UpdateDesign(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "id")
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid design ID", err)
		return
	}

	var req models.UpdateDesignRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	design, err := h.designService.UpdateDesign(r.Context(), id, &req)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to update design", err)
		return
	}

	respondJSON(w, http.StatusOK, design)
}

// AutoSave handles PATCH /designs/{id}/autosave
func (h *DesignHandler) AutoSave(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "id")
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid design ID", err)
		return
	}

	var req models.AutoSaveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	if err := h.designService.AutoSave(r.Context(), id, &req); err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to autosave design", err)
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "Design autosaved successfully"})
}

// DeleteDesign handles DELETE /designs/{id}
func (h *DesignHandler) DeleteDesign(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "id")
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid design ID", err)
		return
	}

	if err := h.designService.DeleteDesign(r.Context(), id); err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to delete design", err)
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "Design deleted successfully"})
}

// DuplicateDesign handles POST /designs/{id}/duplicate
func (h *DesignHandler) DuplicateDesign(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "id")
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid design ID", err)
		return
	}

	// Get user ID from header (in production, this would come from JWT)
	userIDStr := r.Header.Get("X-User-ID")
	if userIDStr == "" {
		respondError(w, http.StatusBadRequest, "X-User-ID header is required", nil)
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid user ID", err)
		return
	}

	design, err := h.designService.DuplicateDesign(r.Context(), id, userID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to duplicate design", err)
		return
	}

	respondJSON(w, http.StatusCreated, design)
}

// GetVersionHistory handles GET /designs/{id}/versions
func (h *DesignHandler) GetVersionHistory(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "id")
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid design ID", err)
		return
	}

	pagination := parsePagination(r)

	response, err := h.designService.GetVersionHistory(r.Context(), id, pagination)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to get version history", err)
		return
	}

	respondJSON(w, http.StatusOK, response)
}

// Helper function to parse pagination parameters
func parsePagination(r *http.Request) models.PaginationParams {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	return models.PaginationParams{
		Page:  page,
		Limit: limit,
	}
}
