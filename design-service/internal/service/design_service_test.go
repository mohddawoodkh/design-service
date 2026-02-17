package service

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"design-service/internal/models"
	"design-service/internal/validator"

	"github.com/google/uuid"
)

// MockDesignRepository is a mock implementation of DesignRepository
type MockDesignRepository struct {
	designs map[uuid.UUID]*models.Design
}

func NewMockDesignRepository() *MockDesignRepository {
	return &MockDesignRepository{
		designs: make(map[uuid.UUID]*models.Design),
	}
}

func (m *MockDesignRepository) Create(ctx context.Context, design *models.Design) error {
	design.ID = uuid.New()
	design.CreatedAt = time.Now()
	design.UpdatedAt = time.Now()
	m.designs[design.ID] = design
	return nil
}

func (m *MockDesignRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Design, error) {
	design, ok := m.designs[id]
	if !ok {
		return nil, sql.ErrNoRows
	}
	return design, nil
}

func (m *MockDesignRepository) Update(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error {
	design, ok := m.designs[id]
	if !ok {
		return sql.ErrNoRows
	}

	// Apply updates
	if name, ok := updates["name"].(string); ok {
		design.Name = name
	}
	if canvasJSON, ok := updates["canvas_json"].(models.JSONB); ok {
		design.CanvasJSON = canvasJSON
	}
	design.UpdatedAt = time.Now()
	return nil
}

func (m *MockDesignRepository) SoftDelete(ctx context.Context, id uuid.UUID) error {
	design, ok := m.designs[id]
	if !ok {
		return sql.ErrNoRows
	}
	design.IsDeleted = true
	return nil
}

func (m *MockDesignRepository) Duplicate(ctx context.Context, originalID uuid.UUID, userID uuid.UUID) (*models.Design, error) {
	original, ok := m.designs[originalID]
	if !ok {
		return nil, sql.ErrNoRows
	}

	newDesign := &models.Design{
		ID:           uuid.New(),
		UserID:       userID,
		Name:         original.Name + " (Copy)",
		CanvasJSON:   original.CanvasJSON,
		ThumbnailURL: original.ThumbnailURL,
		IsDeleted:    false,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	m.designs[newDesign.ID] = newDesign
	return newDesign, nil
}

func (m *MockDesignRepository) ListByUserID(ctx context.Context, userID uuid.UUID, pagination models.PaginationParams) ([]*models.Design, int64, error) {
	var results []*models.Design
	for _, design := range m.designs {
		if design.UserID == userID && !design.IsDeleted {
			results = append(results, design)
		}
	}
	return results, int64(len(results)), nil
}

// MockVersionRepository is a mock implementation of VersionRepository
type MockVersionRepository struct {
	versions       map[uuid.UUID][]*models.DesignVersion
	versionCounter map[uuid.UUID]int
}

func NewMockVersionRepository() *MockVersionRepository {
	return &MockVersionRepository{
		versions:       make(map[uuid.UUID][]*models.DesignVersion),
		versionCounter: make(map[uuid.UUID]int),
	}
}

func (m *MockVersionRepository) Create(ctx context.Context, version *models.DesignVersion) error {
	version.ID = uuid.New()
	version.CreatedAt = time.Now()
	m.versions[version.DesignID] = append(m.versions[version.DesignID], version)
	return nil
}

func (m *MockVersionRepository) GetLatestVersionNumber(ctx context.Context, designID uuid.UUID) (int, error) {
	count := m.versionCounter[designID]
	m.versionCounter[designID] = count + 1
	return count, nil
}

func (m *MockVersionRepository) ListByDesignID(ctx context.Context, designID uuid.UUID, pagination models.PaginationParams) ([]*models.DesignVersion, int64, error) {
	versions := m.versions[designID]
	return versions, int64(len(versions)), nil
}

func (m *MockVersionRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.DesignVersion, error) {
	for _, versions := range m.versions {
		for _, v := range versions {
			if v.ID == id {
				return v, nil
			}
		}
	}
	return nil, sql.ErrNoRows
}

func TestDesignService_CreateDesign(t *testing.T) {
	mockDesignRepo := NewMockDesignRepository()
	mockVersionRepo := NewMockVersionRepository()
	val := validator.NewValidator()

	service := NewDesignService(mockDesignRepo, mockVersionRepo, val)

	tests := []struct {
		name    string
		req     *models.CreateDesignRequest
		wantErr bool
	}{
		{
			name: "valid design creation",
			req: &models.CreateDesignRequest{
				UserID: uuid.New(),
				Name:   "Test Design",
				CanvasJSON: models.JSONB{
					"version": "1.0",
					"objects": []interface{}{},
				},
			},
			wantErr: false,
		},
		{
			name: "empty design name",
			req: &models.CreateDesignRequest{
				UserID: uuid.New(),
				Name:   "",
				CanvasJSON: models.JSONB{
					"version": "1.0",
					"objects": []interface{}{},
				},
			},
			wantErr: true,
		},
		{
			name: "invalid canvas JSON - missing version",
			req: &models.CreateDesignRequest{
				UserID: uuid.New(),
				Name:   "Test Design",
				CanvasJSON: models.JSONB{
					"objects": []interface{}{},
				},
			},
			wantErr: true,
		},
		{
			name: "invalid canvas JSON - missing objects",
			req: &models.CreateDesignRequest{
				UserID: uuid.New(),
				Name:   "Test Design",
				CanvasJSON: models.JSONB{
					"version": "1.0",
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			design, err := service.CreateDesign(ctx, tt.req)

			if (err != nil) != tt.wantErr {
				t.Errorf("CreateDesign() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if design == nil {
					t.Error("CreateDesign() returned nil design")
					return
				}
				if design.ID == uuid.Nil {
					t.Error("CreateDesign() design ID is nil")
				}
				if design.Name != tt.req.Name {
					t.Errorf("CreateDesign() name = %v, want %v", design.Name, tt.req.Name)
				}
			}
		})
	}
}

func TestDesignService_GetDesign(t *testing.T) {
	mockDesignRepo := NewMockDesignRepository()
	mockVersionRepo := NewMockVersionRepository()
	val := validator.NewValidator()

	service := NewDesignService(mockDesignRepo, mockVersionRepo, val)

	// Create a test design
	ctx := context.Background()
	userID := uuid.New()
	createReq := &models.CreateDesignRequest{
		UserID: userID,
		Name:   "Test Design",
		CanvasJSON: models.JSONB{
			"version": "1.0",
			"objects": []interface{}{},
		},
	}

	createdDesign, err := service.CreateDesign(ctx, createReq)
	if err != nil {
		t.Fatalf("Failed to create test design: %v", err)
	}

	tests := []struct {
		name    string
		id      uuid.UUID
		wantErr bool
	}{
		{
			name:    "get existing design",
			id:      createdDesign.ID,
			wantErr: false,
		},
		{
			name:    "get non-existent design",
			id:      uuid.New(),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			design, err := service.GetDesign(ctx, tt.id)

			if (err != nil) != tt.wantErr {
				t.Errorf("GetDesign() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && design == nil {
				t.Error("GetDesign() returned nil design")
			}
		})
	}
}

func TestDesignService_UpdateDesign(t *testing.T) {
	mockDesignRepo := NewMockDesignRepository()
	mockVersionRepo := NewMockVersionRepository()
	val := validator.NewValidator()

	service := NewDesignService(mockDesignRepo, mockVersionRepo, val)

	// Create a test design
	ctx := context.Background()
	userID := uuid.New()
	createReq := &models.CreateDesignRequest{
		UserID: userID,
		Name:   "Original Design",
		CanvasJSON: models.JSONB{
			"version": "1.0",
			"objects": []interface{}{},
		},
	}

	createdDesign, err := service.CreateDesign(ctx, createReq)
	if err != nil {
		t.Fatalf("Failed to create test design: %v", err)
	}

	tests := []struct {
		name    string
		id      uuid.UUID
		req     *models.UpdateDesignRequest
		wantErr bool
	}{
		{
			name: "update name only",
			id:   createdDesign.ID,
			req: &models.UpdateDesignRequest{
				Name: stringPtr("Updated Design"),
			},
			wantErr: false,
		},
		{
			name: "update canvas JSON",
			id:   createdDesign.ID,
			req: &models.UpdateDesignRequest{
				CanvasJSON: &models.JSONB{
					"version": "1.0",
					"objects": []interface{}{
						map[string]interface{}{"type": "rect"},
					},
				},
			},
			wantErr: false,
		},
		{
			name: "update non-existent design",
			id:   uuid.New(),
			req: &models.UpdateDesignRequest{
				Name: stringPtr("Updated Design"),
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			design, err := service.UpdateDesign(ctx, tt.id, tt.req)

			if (err != nil) != tt.wantErr {
				t.Errorf("UpdateDesign() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && design == nil {
				t.Error("UpdateDesign() returned nil design")
			}
		})
	}
}

func TestDesignService_DeleteDesign(t *testing.T) {
	mockDesignRepo := NewMockDesignRepository()
	mockVersionRepo := NewMockVersionRepository()
	val := validator.NewValidator()

	service := NewDesignService(mockDesignRepo, mockVersionRepo, val)

	// Create a test design
	ctx := context.Background()
	userID := uuid.New()
	createReq := &models.CreateDesignRequest{
		UserID: userID,
		Name:   "Test Design",
		CanvasJSON: models.JSONB{
			"version": "1.0",
			"objects": []interface{}{},
		},
	}

	createdDesign, err := service.CreateDesign(ctx, createReq)
	if err != nil {
		t.Fatalf("Failed to create test design: %v", err)
	}

	tests := []struct {
		name    string
		id      uuid.UUID
		wantErr bool
	}{
		{
			name:    "delete existing design",
			id:      createdDesign.ID,
			wantErr: false,
		},
		{
			name:    "delete non-existent design",
			id:      uuid.New(),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.DeleteDesign(ctx, tt.id)

			if (err != nil) != tt.wantErr {
				t.Errorf("DeleteDesign() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestDesignService_DuplicateDesign(t *testing.T) {
	mockDesignRepo := NewMockDesignRepository()
	mockVersionRepo := NewMockVersionRepository()
	val := validator.NewValidator()

	service := NewDesignService(mockDesignRepo, mockVersionRepo, val)

	// Create a test design
	ctx := context.Background()
	userID := uuid.New()
	createReq := &models.CreateDesignRequest{
		UserID: userID,
		Name:   "Original Design",
		CanvasJSON: models.JSONB{
			"version": "1.0",
			"objects": []interface{}{},
		},
	}

	createdDesign, err := service.CreateDesign(ctx, createReq)
	if err != nil {
		t.Fatalf("Failed to create test design: %v", err)
	}

	duplicated, err := service.DuplicateDesign(ctx, createdDesign.ID, userID)
	if err != nil {
		t.Fatalf("DuplicateDesign() error = %v", err)
	}

	if duplicated.ID == createdDesign.ID {
		t.Error("DuplicateDesign() duplicate has same ID as original")
	}

	if duplicated.Name != "Original Design (Copy)" {
		t.Errorf("DuplicateDesign() name = %v, want %v", duplicated.Name, "Original Design (Copy)")
	}
}

// Helper functions
func stringPtr(s string) *string {
	return &s
}

// BenchmarkCreateDesign benchmarks design creation
func BenchmarkCreateDesign(b *testing.B) {
	mockDesignRepo := NewMockDesignRepository()
	mockVersionRepo := NewMockVersionRepository()
	val := validator.NewValidator()

	service := NewDesignService(mockDesignRepo, mockVersionRepo, val)
	ctx := context.Background()

	userID := uuid.New()
	req := &models.CreateDesignRequest{
		UserID: userID,
		Name:   "Benchmark Design",
		CanvasJSON: models.JSONB{
			"version": "1.0",
			"objects": []interface{}{},
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = service.CreateDesign(ctx, req)
	}
}
