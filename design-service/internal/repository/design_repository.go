package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"design-service/internal/models"

	"github.com/google/uuid"
)

// DesignRepository handles database operations for designs
type DesignRepository struct {
	db *sql.DB
}

// NewDesignRepository creates a new design repository
func NewDesignRepository(db *sql.DB) *DesignRepository {
	return &DesignRepository{db: db}
}

// Create creates a new design
func (r *DesignRepository) Create(ctx context.Context, design *models.Design) error {
	query := `
		INSERT INTO designs (user_id, name, canvas_json, thumbnail_url)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRowContext(
		ctx,
		query,
		design.UserID,
		design.Name,
		design.CanvasJSON,
		design.ThumbnailURL,
	).Scan(&design.ID, &design.CreatedAt, &design.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create design: %w", err)
	}

	return nil
}

// GetByID retrieves a design by ID
func (r *DesignRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Design, error) {
	query := `
		SELECT id, user_id, name, canvas_json, thumbnail_url, is_deleted, created_at, updated_at
		FROM designs
		WHERE id = $1
	`

	design := &models.Design{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&design.ID,
		&design.UserID,
		&design.Name,
		&design.CanvasJSON,
		&design.ThumbnailURL,
		&design.IsDeleted,
		&design.CreatedAt,
		&design.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, errors.New("design not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get design: %w", err)
	}

	return design, nil
}

// Update updates a design
func (r *DesignRepository) Update(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error {
	query := `UPDATE designs SET `
	args := []interface{}{}
	argPos := 1

	for key, value := range updates {
		if argPos > 1 {
			query += ", "
		}
		query += fmt.Sprintf("%s = $%d", key, argPos)
		args = append(args, value)
		argPos++
	}

	query += fmt.Sprintf(" WHERE id = $%d", argPos)
	args = append(args, id)

	result, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to update design: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return errors.New("design not found")
	}

	return nil
}

// SoftDelete soft deletes a design
func (r *DesignRepository) SoftDelete(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE designs SET is_deleted = true WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete design: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return errors.New("design not found")
	}

	return nil
}

// Duplicate creates a copy of a design
func (r *DesignRepository) Duplicate(ctx context.Context, originalID uuid.UUID, userID uuid.UUID) (*models.Design, error) {
	// First get the original design
	original, err := r.GetByID(ctx, originalID)
	if err != nil {
		return nil, err
	}

	// Create new design with duplicated data
	newDesign := &models.Design{
		UserID:       userID,
		Name:         original.Name + " (Copy)",
		CanvasJSON:   original.CanvasJSON,
		ThumbnailURL: original.ThumbnailURL,
	}

	if err := r.Create(ctx, newDesign); err != nil {
		return nil, err
	}

	return newDesign, nil
}

// ListByUserID lists designs for a user with pagination
func (r *DesignRepository) ListByUserID(ctx context.Context, userID uuid.UUID, pagination models.PaginationParams) ([]*models.Design, int64, error) {
	// Get total count
	var totalCount int64
	countQuery := `SELECT COUNT(*) FROM designs WHERE user_id = $1 AND is_deleted = false`
	err := r.db.QueryRowContext(ctx, countQuery, userID).Scan(&totalCount)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count designs: %w", err)
	}

	// Get paginated results
	offset := (pagination.Page - 1) * pagination.Limit
	query := `
		SELECT id, user_id, name, canvas_json, thumbnail_url, is_deleted, created_at, updated_at
		FROM designs
		WHERE user_id = $1 AND is_deleted = false
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.QueryContext(ctx, query, userID, pagination.Limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list designs: %w", err)
	}
	defer rows.Close()

	designs := []*models.Design{}
	for rows.Next() {
		design := &models.Design{}
		err := rows.Scan(
			&design.ID,
			&design.UserID,
			&design.Name,
			&design.CanvasJSON,
			&design.ThumbnailURL,
			&design.IsDeleted,
			&design.CreatedAt,
			&design.UpdatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan design: %w", err)
		}
		designs = append(designs, design)
	}

	return designs, totalCount, nil
}
