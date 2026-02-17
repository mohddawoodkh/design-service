package models

import (
	"database/sql/driver"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// JSONB is a custom type for PostgreSQL JSONB
type JSONB map[string]interface{}

// Value implements the driver.Valuer interface
func (j JSONB) Value() (driver.Value, error) {
	return json.Marshal(j)
}

// Scan implements the sql.Scanner interface
func (j *JSONB) Scan(value interface{}) error {
	if value == nil {
		*j = make(JSONB)
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, j)
}

// Design represents a user's design
type Design struct {
	ID           uuid.UUID  `json:"id"`
	UserID       uuid.UUID  `json:"user_id"`
	Name         string     `json:"name"`
	CanvasJSON   JSONB      `json:"canvas_json"`
	ThumbnailURL *string    `json:"thumbnail_url,omitempty"`
	IsDeleted    bool       `json:"is_deleted"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// DesignVersion represents a historical version of a design
type DesignVersion struct {
	ID            uuid.UUID `json:"id"`
	DesignID      uuid.UUID `json:"design_id"`
	VersionNumber int       `json:"version_number"`
	CanvasJSON    JSONB     `json:"canvas_json"`
	CreatedAt     time.Time `json:"created_at"`
}

// Asset represents an uploaded file (image or font)
type Asset struct {
	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"user_id"`
	Type      string    `json:"type"` // "image" or "font"
	FileURL   string    `json:"file_url"`
	FileSize  int64     `json:"file_size"`
	MimeType  string    `json:"mime_type"`
	CreatedAt time.Time `json:"created_at"`
}

// Template represents a design template
type Template struct {
	ID         uuid.UUID `json:"id"`
	Name       string    `json:"name"`
	Category   *string   `json:"category,omitempty"`
	PreviewURL *string   `json:"preview_url,omitempty"`
	CanvasJSON JSONB     `json:"canvas_json"`
	IsPublic   bool      `json:"is_public"`
	CreatedAt  time.Time `json:"created_at"`
}

// CreateDesignRequest represents the request to create a new design
type CreateDesignRequest struct {
	UserID       uuid.UUID `json:"user_id"`
	Name         string    `json:"name"`
	CanvasJSON   JSONB     `json:"canvas_json"`
	ThumbnailURL *string   `json:"thumbnail_url,omitempty"`
}

// UpdateDesignRequest represents the request to update a design
type UpdateDesignRequest struct {
	Name         *string `json:"name,omitempty"`
	CanvasJSON   *JSONB  `json:"canvas_json,omitempty"`
	ThumbnailURL *string `json:"thumbnail_url,omitempty"`
}

// AutoSaveRequest represents the autosave request
type AutoSaveRequest struct {
	CanvasJSON JSONB `json:"canvas_json"`
}

// CreateTemplateRequest represents the request to create a template
type CreateTemplateRequest struct {
	Name       string  `json:"name"`
	Category   *string `json:"category,omitempty"`
	PreviewURL *string `json:"preview_url,omitempty"`
	CanvasJSON JSONB   `json:"canvas_json"`
	IsPublic   bool    `json:"is_public"`
}

// PaginationParams represents pagination parameters
type PaginationParams struct {
	Page  int
	Limit int
}

// PaginatedResponse represents a paginated response
type PaginatedResponse struct {
	Data       interface{} `json:"data"`
	Page       int         `json:"page"`
	Limit      int         `json:"limit"`
	TotalCount int64       `json:"total_count"`
	TotalPages int         `json:"total_pages"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}
