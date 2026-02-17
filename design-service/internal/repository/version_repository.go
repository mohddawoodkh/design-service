package repository

import (
	"context"
	"database/sql"
	"fmt"

	"design-service/internal/models"

	"github.com/google/uuid"
)

// VersionRepository handles database operations for design versions
type VersionRepository struct {
	db *sql.DB
}

// NewVersionRepository creates a new version repository
func NewVersionRepository(db *sql.DB) *VersionRepository {
	return &VersionRepository{db: db}
}

// Create creates a new version
func (r *VersionRepository) Create(ctx context.Context, version *models.DesignVersion) error {
	query := `
		INSERT INTO design_versions (design_id, version_number, canvas_json)
		VALUES ($1, $2, $3)
		RETURNING id, created_at
	`

	err := r.db.QueryRowContext(
		ctx,
		query,
		version.DesignID,
		version.VersionNumber,
		version.CanvasJSON,
	).Scan(&version.ID, &version.CreatedAt)

	if err != nil {
		return fmt.Errorf("failed to create version: %w", err)
	}

	return nil
}

// GetLatestVersionNumber gets the latest version number for a design
func (r *VersionRepository) GetLatestVersionNumber(ctx context.Context, designID uuid.UUID) (int, error) {
	query := `
		SELECT COALESCE(MAX(version_number), 0)
		FROM design_versions
		WHERE design_id = $1
	`

	var versionNumber int
	err := r.db.QueryRowContext(ctx, query, designID).Scan(&versionNumber)
	if err != nil {
		return 0, fmt.Errorf("failed to get latest version number: %w", err)
	}

	return versionNumber, nil
}

// ListByDesignID lists all versions for a design
func (r *VersionRepository) ListByDesignID(ctx context.Context, designID uuid.UUID, pagination models.PaginationParams) ([]*models.DesignVersion, int64, error) {
	// Get total count
	var totalCount int64
	countQuery := `SELECT COUNT(*) FROM design_versions WHERE design_id = $1`
	err := r.db.QueryRowContext(ctx, countQuery, designID).Scan(&totalCount)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count versions: %w", err)
	}

	// Get paginated results
	offset := (pagination.Page - 1) * pagination.Limit
	query := `
		SELECT id, design_id, version_number, canvas_json, created_at
		FROM design_versions
		WHERE design_id = $1
		ORDER BY version_number DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.QueryContext(ctx, query, designID, pagination.Limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list versions: %w", err)
	}
	defer rows.Close()

	versions := []*models.DesignVersion{}
	for rows.Next() {
		version := &models.DesignVersion{}
		err := rows.Scan(
			&version.ID,
			&version.DesignID,
			&version.VersionNumber,
			&version.CanvasJSON,
			&version.CreatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan version: %w", err)
		}
		versions = append(versions, version)
	}

	return versions, totalCount, nil
}

// GetByID retrieves a specific version
func (r *VersionRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.DesignVersion, error) {
	query := `
		SELECT id, design_id, version_number, canvas_json, created_at
		FROM design_versions
		WHERE id = $1
	`

	version := &models.DesignVersion{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&version.ID,
		&version.DesignID,
		&version.VersionNumber,
		&version.CanvasJSON,
		&version.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("version not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get version: %w", err)
	}

	return version, nil
}
