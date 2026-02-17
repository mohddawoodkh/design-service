package service

import (
	"context"
	"fmt"
	"time"

	"design-service/internal/models"
	"design-service/internal/repository"
	"design-service/internal/validator"

	"github.com/google/uuid"
)

// DesignService handles business logic for designs
type DesignService struct {
	designRepo  repository.DesignRepositoryInterface
	versionRepo repository.VersionRepositoryInterface
	validator   *validator.Validator
}

// NewDesignService creates a new design service
func NewDesignService(
	designRepo repository.DesignRepositoryInterface,
	versionRepo repository.VersionRepositoryInterface,
	validator *validator.Validator,
) *DesignService {
	return &DesignService{
		designRepo:  designRepo,
		versionRepo: versionRepo,
		validator:   validator,
	}
}

// CreateDesign creates a new design
func (s *DesignService) CreateDesign(ctx context.Context, req *models.CreateDesignRequest) (*models.Design, error) {
	// Validate design name
	if err := s.validator.ValidateDesignName(req.Name); err != nil {
		return nil, err
	}

	// Validate canvas JSON
	if err := s.validator.ValidateCanvasJSON(req.CanvasJSON); err != nil {
		return nil, err
	}

	// Create design
	design := &models.Design{
		UserID:       req.UserID,
		Name:         req.Name,
		CanvasJSON:   req.CanvasJSON,
		ThumbnailURL: req.ThumbnailURL,
		IsDeleted:    false,
	}

	// Set timeout for DB operation
	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := s.designRepo.Create(dbCtx, design); err != nil {
		return nil, err
	}

	// Create initial version (version 1)
	version := &models.DesignVersion{
		DesignID:      design.ID,
		VersionNumber: 1,
		CanvasJSON:    req.CanvasJSON,
	}

	if err := s.versionRepo.Create(dbCtx, version); err != nil {
		return nil, fmt.Errorf("failed to create initial version: %w", err)
	}

	return design, nil
}

// GetDesign retrieves a design by ID
func (s *DesignService) GetDesign(ctx context.Context, id uuid.UUID) (*models.Design, error) {
	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	design, err := s.designRepo.GetByID(dbCtx, id)
	if err != nil {
		return nil, err
	}

	if design.IsDeleted {
		return nil, fmt.Errorf("design has been deleted")
	}

	return design, nil
}

// UpdateDesign updates a design
func (s *DesignService) UpdateDesign(ctx context.Context, id uuid.UUID, req *models.UpdateDesignRequest) (*models.Design, error) {
	// Get existing design
	design, err := s.GetDesign(ctx, id)
	if err != nil {
		return nil, err
	}

	// Prepare updates
	updates := make(map[string]interface{})

	if req.Name != nil {
		if err := s.validator.ValidateDesignName(*req.Name); err != nil {
			return nil, err
		}
		updates["name"] = *req.Name
	}

	if req.CanvasJSON != nil {
		if err := s.validator.ValidateCanvasJSON(*req.CanvasJSON); err != nil {
			return nil, err
		}
		updates["canvas_json"] = *req.CanvasJSON
	}

	if req.ThumbnailURL != nil {
		updates["thumbnail_url"] = *req.ThumbnailURL
	}

	if len(updates) == 0 {
		return design, nil
	}

	// Update design
	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := s.designRepo.Update(dbCtx, id, updates); err != nil {
		return nil, err
	}

	// If canvas was updated, create a new version
	if req.CanvasJSON != nil {
		latestVersion, err := s.versionRepo.GetLatestVersionNumber(dbCtx, id)
		if err != nil {
			return nil, err
		}

		version := &models.DesignVersion{
			DesignID:      id,
			VersionNumber: latestVersion + 1,
			CanvasJSON:    *req.CanvasJSON,
		}

		if err := s.versionRepo.Create(dbCtx, version); err != nil {
			return nil, fmt.Errorf("failed to create version: %w", err)
		}
	}

	// Return updated design
	return s.GetDesign(ctx, id)
}

// AutoSave handles autosave functionality
func (s *DesignService) AutoSave(ctx context.Context, id uuid.UUID, req *models.AutoSaveRequest) error {
	// Validate canvas JSON
	if err := s.validator.ValidateCanvasJSON(req.CanvasJSON); err != nil {
		return err
	}

	// Update only the canvas JSON
	updates := map[string]interface{}{
		"canvas_json": req.CanvasJSON,
	}

	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := s.designRepo.Update(dbCtx, id, updates); err != nil {
		return err
	}

	// Create a new version
	latestVersion, err := s.versionRepo.GetLatestVersionNumber(dbCtx, id)
	if err != nil {
		return err
	}

	version := &models.DesignVersion{
		DesignID:      id,
		VersionNumber: latestVersion + 1,
		CanvasJSON:    req.CanvasJSON,
	}

	if err := s.versionRepo.Create(dbCtx, version); err != nil {
		return fmt.Errorf("failed to create version: %w", err)
	}

	return nil
}

// DeleteDesign soft deletes a design
func (s *DesignService) DeleteDesign(ctx context.Context, id uuid.UUID) error {
	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	return s.designRepo.SoftDelete(dbCtx, id)
}

// DuplicateDesign creates a copy of a design
func (s *DesignService) DuplicateDesign(ctx context.Context, id uuid.UUID, userID uuid.UUID) (*models.Design, error) {
	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	// Ensure original design exists and is not deleted
	original, err := s.GetDesign(ctx, id)
	if err != nil {
		return nil, err
	}

	// Duplicate the design
	newDesign, err := s.designRepo.Duplicate(dbCtx, original.ID, userID)
	if err != nil {
		return nil, err
	}

	// Create initial version for duplicated design
	version := &models.DesignVersion{
		DesignID:      newDesign.ID,
		VersionNumber: 1,
		CanvasJSON:    newDesign.CanvasJSON,
	}

	if err := s.versionRepo.Create(dbCtx, version); err != nil {
		return nil, fmt.Errorf("failed to create initial version for duplicate: %w", err)
	}

	return newDesign, nil
}

// GetVersionHistory retrieves version history for a design
func (s *DesignService) GetVersionHistory(ctx context.Context, id uuid.UUID, pagination models.PaginationParams) (*models.PaginatedResponse, error) {
	// Ensure design exists
	if _, err := s.GetDesign(ctx, id); err != nil {
		return nil, err
	}

	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	versions, totalCount, err := s.versionRepo.ListByDesignID(dbCtx, id, pagination)
	if err != nil {
		return nil, err
	}

	totalPages := int(totalCount) / pagination.Limit
	if int(totalCount)%pagination.Limit != 0 {
		totalPages++
	}

	return &models.PaginatedResponse{
		Data:       versions,
		Page:       pagination.Page,
		Limit:      pagination.Limit,
		TotalCount: totalCount,
		TotalPages: totalPages,
	}, nil
}
