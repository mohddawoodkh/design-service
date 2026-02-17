package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"design-service/internal/models"

	"github.com/google/uuid"
)

// AssetRepository handles database operations for assets
type AssetRepository struct {
	db *sql.DB
}

// NewAssetRepository creates a new asset repository
func NewAssetRepository(db *sql.DB) *AssetRepository {
	return &AssetRepository{db: db}
}

// Create creates a new asset
func (r *AssetRepository) Create(ctx context.Context, asset *models.Asset) error {
	query := `
		INSERT INTO assets (user_id, type, file_url, file_size, mime_type)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at
	`

	err := r.db.QueryRowContext(
		ctx,
		query,
		asset.UserID,
		asset.Type,
		asset.FileURL,
		asset.FileSize,
		asset.MimeType,
	).Scan(&asset.ID, &asset.CreatedAt)

	if err != nil {
		return fmt.Errorf("failed to create asset: %w", err)
	}

	return nil
}

// GetByID retrieves an asset by ID
func (r *AssetRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Asset, error) {
	query := `
		SELECT id, user_id, type, file_url, file_size, mime_type, created_at
		FROM assets
		WHERE id = $1
	`

	asset := &models.Asset{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&asset.ID,
		&asset.UserID,
		&asset.Type,
		&asset.FileURL,
		&asset.FileSize,
		&asset.MimeType,
		&asset.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, errors.New("asset not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get asset: %w", err)
	}

	return asset, nil
}

// ListByUserID lists assets for a user with optional type filter
func (r *AssetRepository) ListByUserID(ctx context.Context, userID uuid.UUID, assetType string, pagination models.PaginationParams) ([]*models.Asset, int64, error) {
	// Build query based on whether type filter is provided
	var countQuery, listQuery string
	var args []interface{}

	if assetType != "" {
		countQuery = `SELECT COUNT(*) FROM assets WHERE user_id = $1 AND type = $2`
		args = []interface{}{userID, assetType}
	} else {
		countQuery = `SELECT COUNT(*) FROM assets WHERE user_id = $1`
		args = []interface{}{userID}
	}

	// Get total count
	var totalCount int64
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&totalCount)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count assets: %w", err)
	}

	// Build list query
	offset := (pagination.Page - 1) * pagination.Limit
	if assetType != "" {
		listQuery = `
			SELECT id, user_id, type, file_url, file_size, mime_type, created_at
			FROM assets
			WHERE user_id = $1 AND type = $2
			ORDER BY created_at DESC
			LIMIT $3 OFFSET $4
		`
		args = []interface{}{userID, assetType, pagination.Limit, offset}
	} else {
		listQuery = `
			SELECT id, user_id, type, file_url, file_size, mime_type, created_at
			FROM assets
			WHERE user_id = $1
			ORDER BY created_at DESC
			LIMIT $2 OFFSET $3
		`
		args = []interface{}{userID, pagination.Limit, offset}
	}

	rows, err := r.db.QueryContext(ctx, listQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list assets: %w", err)
	}
	defer rows.Close()

	assets := []*models.Asset{}
	for rows.Next() {
		asset := &models.Asset{}
		err := rows.Scan(
			&asset.ID,
			&asset.UserID,
			&asset.Type,
			&asset.FileURL,
			&asset.FileSize,
			&asset.MimeType,
			&asset.CreatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan asset: %w", err)
		}
		assets = append(assets, asset)
	}

	return assets, totalCount, nil
}

// Delete deletes an asset
func (r *AssetRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM assets WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete asset: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return errors.New("asset not found")
	}

	return nil
}
