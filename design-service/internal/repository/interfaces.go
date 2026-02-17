package repository

import (
	"context"

	"design-service/internal/models"

	"github.com/google/uuid"
)

// DesignRepositoryInterface defines the interface for design repository
type DesignRepositoryInterface interface {
	Create(ctx context.Context, design *models.Design) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Design, error)
	Update(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error
	SoftDelete(ctx context.Context, id uuid.UUID) error
	Duplicate(ctx context.Context, originalID uuid.UUID, userID uuid.UUID) (*models.Design, error)
	ListByUserID(ctx context.Context, userID uuid.UUID, pagination models.PaginationParams) ([]*models.Design, int64, error)
}

// VersionRepositoryInterface defines the interface for version repository
type VersionRepositoryInterface interface {
	Create(ctx context.Context, version *models.DesignVersion) error
	GetLatestVersionNumber(ctx context.Context, designID uuid.UUID) (int, error)
	ListByDesignID(ctx context.Context, designID uuid.UUID, pagination models.PaginationParams) ([]*models.DesignVersion, int64, error)
	GetByID(ctx context.Context, id uuid.UUID) (*models.DesignVersion, error)
}

// AssetRepositoryInterface defines the interface for asset repository
type AssetRepositoryInterface interface {
	Create(ctx context.Context, asset *models.Asset) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Asset, error)
	ListByUserID(ctx context.Context, userID uuid.UUID, assetType string, pagination models.PaginationParams) ([]*models.Asset, int64, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

// TemplateRepositoryInterface defines the interface for template repository
type TemplateRepositoryInterface interface {
	Create(ctx context.Context, template *models.Template) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Template, error)
	List(ctx context.Context, category string, pagination models.PaginationParams) ([]*models.Template, int64, error)
	Delete(ctx context.Context, id uuid.UUID) error
}
