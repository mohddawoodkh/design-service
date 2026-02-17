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

// TemplateService handles business logic for templates
type TemplateService struct {
	templateRepo repository.TemplateRepositoryInterface
	designRepo   repository.DesignRepositoryInterface
	validator    *validator.Validator
}

// NewTemplateService creates a new template service
func NewTemplateService(
	templateRepo repository.TemplateRepositoryInterface,
	designRepo repository.DesignRepositoryInterface,
	validator *validator.Validator,
) *TemplateService {
	return &TemplateService{
		templateRepo: templateRepo,
		designRepo:   designRepo,
		validator:    validator,
	}
}

// CreateTemplate creates a new template
func (s *TemplateService) CreateTemplate(ctx context.Context, req *models.CreateTemplateRequest) (*models.Template, error) {
	// Validate template name
	if err := s.validator.ValidateTemplateName(req.Name); err != nil {
		return nil, err
	}

	// Validate canvas JSON
	if err := s.validator.ValidateCanvasJSON(req.CanvasJSON); err != nil {
		return nil, err
	}

	// Create template
	template := &models.Template{
		Name:       req.Name,
		Category:   req.Category,
		PreviewURL: req.PreviewURL,
		CanvasJSON: req.CanvasJSON,
		IsPublic:   req.IsPublic,
	}

	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := s.templateRepo.Create(dbCtx, template); err != nil {
		return nil, err
	}

	return template, nil
}

// GetTemplate retrieves a template by ID
func (s *TemplateService) GetTemplate(ctx context.Context, id uuid.UUID) (*models.Template, error) {
	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	return s.templateRepo.GetByID(dbCtx, id)
}

// ListTemplates lists all public templates
func (s *TemplateService) ListTemplates(
	ctx context.Context,
	category string,
	pagination models.PaginationParams,
) (*models.PaginatedResponse, error) {
	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	templates, totalCount, err := s.templateRepo.List(dbCtx, category, pagination)
	if err != nil {
		return nil, err
	}

	totalPages := int(totalCount) / pagination.Limit
	if int(totalCount)%pagination.Limit != 0 {
		totalPages++
	}

	return &models.PaginatedResponse{
		Data:       templates,
		Page:       pagination.Page,
		Limit:      pagination.Limit,
		TotalCount: totalCount,
		TotalPages: totalPages,
	}, nil
}

// ConvertDesignToTemplate converts an existing design into a template
func (s *TemplateService) ConvertDesignToTemplate(
	ctx context.Context,
	designID uuid.UUID,
	name string,
	category *string,
	isPublic bool,
) (*models.Template, error) {
	// Get the design
	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	design, err := s.designRepo.GetByID(dbCtx, designID)
	if err != nil {
		return nil, err
	}

	if design.IsDeleted {
		return nil, fmt.Errorf("cannot convert deleted design to template")
	}

	// Create template from design
	template := &models.Template{
		Name:       name,
		Category:   category,
		PreviewURL: design.ThumbnailURL,
		CanvasJSON: design.CanvasJSON,
		IsPublic:   isPublic,
	}

	if err := s.templateRepo.Create(dbCtx, template); err != nil {
		return nil, err
	}

	return template, nil
}

// DeleteTemplate deletes a template
func (s *TemplateService) DeleteTemplate(ctx context.Context, id uuid.UUID) error {
	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	return s.templateRepo.Delete(dbCtx, id)
}
