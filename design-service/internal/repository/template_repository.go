package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"design-service/internal/models"

	"github.com/google/uuid"
)

// TemplateRepository handles database operations for templates
type TemplateRepository struct {
	db *sql.DB
}

// NewTemplateRepository creates a new template repository
func NewTemplateRepository(db *sql.DB) *TemplateRepository {
	return &TemplateRepository{db: db}
}

// Create creates a new template
func (r *TemplateRepository) Create(ctx context.Context, template *models.Template) error {
	query := `
		INSERT INTO templates (name, category, preview_url, canvas_json, is_public)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at
	`

	err := r.db.QueryRowContext(
		ctx,
		query,
		template.Name,
		template.Category,
		template.PreviewURL,
		template.CanvasJSON,
		template.IsPublic,
	).Scan(&template.ID, &template.CreatedAt)

	if err != nil {
		return fmt.Errorf("failed to create template: %w", err)
	}

	return nil
}

// GetByID retrieves a template by ID
func (r *TemplateRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Template, error) {
	query := `
		SELECT id, name, category, preview_url, canvas_json, is_public, created_at
		FROM templates
		WHERE id = $1
	`

	template := &models.Template{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&template.ID,
		&template.Name,
		&template.Category,
		&template.PreviewURL,
		&template.CanvasJSON,
		&template.IsPublic,
		&template.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, errors.New("template not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get template: %w", err)
	}

	return template, nil
}

// List lists all public templates with optional category filter
func (r *TemplateRepository) List(ctx context.Context, category string, pagination models.PaginationParams) ([]*models.Template, int64, error) {
	// Build query based on whether category filter is provided
	var countQuery, listQuery string
	var args []interface{}

	if category != "" {
		countQuery = `SELECT COUNT(*) FROM templates WHERE is_public = true AND category = $1`
		args = []interface{}{category}
	} else {
		countQuery = `SELECT COUNT(*) FROM templates WHERE is_public = true`
		args = []interface{}{}
	}

	// Get total count
	var totalCount int64
	if len(args) > 0 {
		err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&totalCount)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to count templates: %w", err)
		}
	} else {
		err := r.db.QueryRowContext(ctx, countQuery).Scan(&totalCount)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to count templates: %w", err)
		}
	}

	// Build list query
	offset := (pagination.Page - 1) * pagination.Limit
	if category != "" {
		listQuery = `
			SELECT id, name, category, preview_url, canvas_json, is_public, created_at
			FROM templates
			WHERE is_public = true AND category = $1
			ORDER BY created_at DESC
			LIMIT $2 OFFSET $3
		`
		args = []interface{}{category, pagination.Limit, offset}
	} else {
		listQuery = `
			SELECT id, name, category, preview_url, canvas_json, is_public, created_at
			FROM templates
			WHERE is_public = true
			ORDER BY created_at DESC
			LIMIT $1 OFFSET $2
		`
		args = []interface{}{pagination.Limit, offset}
	}

	rows, err := r.db.QueryContext(ctx, listQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list templates: %w", err)
	}
	defer rows.Close()

	templates := []*models.Template{}
	for rows.Next() {
		template := &models.Template{}
		err := rows.Scan(
			&template.ID,
			&template.Name,
			&template.Category,
			&template.PreviewURL,
			&template.CanvasJSON,
			&template.IsPublic,
			&template.CreatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan template: %w", err)
		}
		templates = append(templates, template)
	}

	return templates, totalCount, nil
}

// Delete deletes a template
func (r *TemplateRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM templates WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete template: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return errors.New("template not found")
	}

	return nil
}
