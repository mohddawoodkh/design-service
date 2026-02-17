package handler

import (
	"net/http"

	"design-service/internal/service"

	"github.com/google/uuid"
)

// AssetHandler handles HTTP requests for assets
type AssetHandler struct {
	assetService *service.AssetService
}

// NewAssetHandler creates a new asset handler
func NewAssetHandler(assetService *service.AssetService) *AssetHandler {
	return &AssetHandler{
		assetService: assetService,
	}
}

// UploadAsset handles POST /assets/upload
func (h *AssetHandler) UploadAsset(w http.ResponseWriter, r *http.Request) {
	// Parse multipart form (max 10MB in memory)
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		respondError(w, http.StatusBadRequest, "Failed to parse multipart form", err)
		return
	}

	// Get user ID from header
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

	// Get file from form
	file, fileHeader, err := r.FormFile("file")
	if err != nil {
		respondError(w, http.StatusBadRequest, "File is required", err)
		return
	}
	defer file.Close()

	// Get asset type (image or font)
	assetType := r.FormValue("type")
	if assetType != "image" && assetType != "font" {
		respondError(w, http.StatusBadRequest, "Invalid asset type. Must be 'image' or 'font'", nil)
		return
	}

	// Upload asset
	asset, err := h.assetService.UploadAsset(r.Context(), userID, file, fileHeader, assetType)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to upload asset", err)
		return
	}

	respondJSON(w, http.StatusCreated, asset)
}

// GetAsset handles GET /assets/{id}
func (h *AssetHandler) GetAsset(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "id")
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid asset ID", err)
		return
	}

	asset, err := h.assetService.GetAsset(r.Context(), id)
	if err != nil {
		respondError(w, http.StatusNotFound, "Asset not found", err)
		return
	}

	respondJSON(w, http.StatusOK, asset)
}

// ListAssets handles GET /assets
func (h *AssetHandler) ListAssets(w http.ResponseWriter, r *http.Request) {
	// Get user ID from header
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

	// Get optional type filter
	assetType := r.URL.Query().Get("type")

	pagination := parsePagination(r)

	response, err := h.assetService.ListUserAssets(r.Context(), userID, assetType, pagination)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to list assets", err)
		return
	}

	respondJSON(w, http.StatusOK, response)
}
