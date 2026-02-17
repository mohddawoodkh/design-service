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

// MockTemplateRepository is a mock implementation of TemplateRepository
type MockTemplateRepository struct {
	templates map[uuid.UUID]*models.Template
}

func NewMockTemplateRepository() *MockTemplateRepository {
	return &MockTemplateRepository{
		templates: make(map[uuid.UUID]*models.Template),
	}
}

func (m *MockTemplateRepository) Create(ctx context.Context, template *models.Template) error {
	template.ID = uuid.New()
	template.CreatedAt = time.Now()
	m.templates[template.ID] = template
	return nil
}

func (m *MockTemplateRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Template, error) {
	template, ok := m.templates[id]
	if !ok {
		return nil, sql.ErrNoRows
	}
	return template, nil
}

func (m *MockTemplateRepository) List(ctx context.Context, category string, pagination models.PaginationParams) ([]*models.Template, int64, error) {
	var results []*models.Template
	for _, template := range m.templates {
		if template.IsPublic && (category == "" || (template.Category != nil && *template.Category == category)) {
			results = append(results, template)
		}
	}
	return results, int64(len(results)), nil
}

func (m *MockTemplateRepository) Delete(ctx context.Context, id uuid.UUID) error {
	_, ok := m.templates[id]
	if !ok {
		return sql.ErrNoRows
	}
	delete(m.templates, id)
	return nil
}

func TestTemplateService_CreateTemplate(t *testing.T) {
	mockTemplateRepo := NewMockTemplateRepository()
	mockDesignRepo := NewMockDesignRepository()
	val := validator.NewValidator()

	service := NewTemplateService(mockTemplateRepo, mockDesignRepo, val)

	tests := []struct {
		name    string
		req     *models.CreateTemplateRequest
		wantErr bool
	}{
		{
			name: "valid template creation",
			req: &models.CreateTemplateRequest{
				Name: "Business Card Template",
				CanvasJSON: models.JSONB{
					"version": "1.0",
					"objects": []interface{}{},
				},
				IsPublic: true,
			},
			wantErr: false,
		},
		{
			name: "empty template name",
			req: &models.CreateTemplateRequest{
				Name: "",
				CanvasJSON: models.JSONB{
					"version": "1.0",
					"objects": []interface{}{},
				},
				IsPublic: true,
			},
			wantErr: true,
		},
		{
			name: "invalid canvas JSON",
			req: &models.CreateTemplateRequest{
				Name: "Template",
				CanvasJSON: models.JSONB{
					"invalid": "structure",
				},
				IsPublic: true,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			template, err := service.CreateTemplate(ctx, tt.req)

			if (err != nil) != tt.wantErr {
				t.Errorf("CreateTemplate() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if template == nil {
					t.Error("CreateTemplate() returned nil template")
					return
				}
				if template.ID == uuid.Nil {
					t.Error("CreateTemplate() template ID is nil")
				}
				if template.Name != tt.req.Name {
					t.Errorf("CreateTemplate() name = %v, want %v", template.Name, tt.req.Name)
				}
			}
		})
	}
}

func TestTemplateService_GetTemplate(t *testing.T) {
	mockTemplateRepo := NewMockTemplateRepository()
	mockDesignRepo := NewMockDesignRepository()
	val := validator.NewValidator()

	service := NewTemplateService(mockTemplateRepo, mockDesignRepo, val)

	// Create a test template
	ctx := context.Background()
	createReq := &models.CreateTemplateRequest{
		Name: "Test Template",
		CanvasJSON: models.JSONB{
			"version": "1.0",
			"objects": []interface{}{},
		},
		IsPublic: true,
	}

	createdTemplate, err := service.CreateTemplate(ctx, createReq)
	if err != nil {
		t.Fatalf("Failed to create test template: %v", err)
	}

	tests := []struct {
		name    string
		id      uuid.UUID
		wantErr bool
	}{
		{
			name:    "get existing template",
			id:      createdTemplate.ID,
			wantErr: false,
		},
		{
			name:    "get non-existent template",
			id:      uuid.New(),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			template, err := service.GetTemplate(ctx, tt.id)

			if (err != nil) != tt.wantErr {
				t.Errorf("GetTemplate() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && template == nil {
				t.Error("GetTemplate() returned nil template")
			}
		})
	}
}

func TestTemplateService_ListTemplates(t *testing.T) {
	mockTemplateRepo := NewMockTemplateRepository()
	mockDesignRepo := NewMockDesignRepository()
	val := validator.NewValidator()

	service := NewTemplateService(mockTemplateRepo, mockDesignRepo, val)

	ctx := context.Background()

	// Create test templates
	categories := []string{"business", "social", "business"}
	for i, category := range categories {
		cat := category
		req := &models.CreateTemplateRequest{
			Name:     "Template " + string(rune(i+'A')),
			Category: &cat,
			CanvasJSON: models.JSONB{
				"version": "1.0",
				"objects": []interface{}{},
			},
			IsPublic: true,
		}
		_, err := service.CreateTemplate(ctx, req)
		if err != nil {
			t.Fatalf("Failed to create test template: %v", err)
		}
	}

	tests := []struct {
		name         string
		category     string
		wantMinCount int
	}{
		{
			name:         "list all templates",
			category:     "",
			wantMinCount: 3,
		},
		{
			name:         "list business templates",
			category:     "business",
			wantMinCount: 2,
		},
		{
			name:         "list social templates",
			category:     "social",
			wantMinCount: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pagination := models.PaginationParams{Page: 1, Limit: 10}
			response, err := service.ListTemplates(ctx, tt.category, pagination)

			if err != nil {
				t.Errorf("ListTemplates() error = %v", err)
				return
			}

			if response == nil {
				t.Error("ListTemplates() returned nil response")
				return
			}

			if int(response.TotalCount) < tt.wantMinCount {
				t.Errorf("ListTemplates() count = %v, want at least %v", response.TotalCount, tt.wantMinCount)
			}
		})
	}
}

func TestTemplateService_ConvertDesignToTemplate(t *testing.T) {
	mockTemplateRepo := NewMockTemplateRepository()
	mockDesignRepo := NewMockDesignRepository()
	mockVersionRepo := NewMockVersionRepository()
	val := validator.NewValidator()

	templateService := NewTemplateService(mockTemplateRepo, mockDesignRepo, val)
	designService := NewDesignService(mockDesignRepo, mockVersionRepo, val)

	ctx := context.Background()

	// Create a design first
	userID := uuid.New()
	designReq := &models.CreateDesignRequest{
		UserID: userID,
		Name:   "Test Design",
		CanvasJSON: models.JSONB{
			"version": "1.0",
			"objects": []interface{}{},
		},
	}

	createdDesign, err := designService.CreateDesign(ctx, designReq)
	if err != nil {
		t.Fatalf("Failed to create test design: %v", err)
	}

	category := "converted"
	template, err := templateService.ConvertDesignToTemplate(
		ctx,
		createdDesign.ID,
		"Converted Template",
		&category,
		true,
	)

	if err != nil {
		t.Errorf("ConvertDesignToTemplate() error = %v", err)
		return
	}

	if template == nil {
		t.Error("ConvertDesignToTemplate() returned nil template")
		return
	}

	if template.Name != "Converted Template" {
		t.Errorf("ConvertDesignToTemplate() name = %v, want %v", template.Name, "Converted Template")
	}

	if template.Category == nil || *template.Category != category {
		t.Errorf("ConvertDesignToTemplate() category = %v, want %v", template.Category, category)
	}
}

// BenchmarkCreateTemplate benchmarks template creation
func BenchmarkCreateTemplate(b *testing.B) {
	mockTemplateRepo := NewMockTemplateRepository()
	mockDesignRepo := NewMockDesignRepository()
	val := validator.NewValidator()

	service := NewTemplateService(mockTemplateRepo, mockDesignRepo, val)
	ctx := context.Background()

	req := &models.CreateTemplateRequest{
		Name: "Benchmark Template",
		CanvasJSON: models.JSONB{
			"version": "1.0",
			"objects": []interface{}{},
		},
		IsPublic: true,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = service.CreateTemplate(ctx, req)
	}
}
