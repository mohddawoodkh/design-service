package functional

import (
	"context"
	"testing"

	"design-service/internal/models"
	"design-service/internal/repository"
	"design-service/internal/service"
	"design-service/internal/validator"

	"github.com/google/uuid"
)

// TestCompleteDesignWorkflow tests the complete design lifecycle
func TestCompleteDesignWorkflow(t *testing.T) {
	// Setup
	mockDesignRepo := newMockDesignRepo()
	mockVersionRepo := newMockVersionRepo()
	val := validator.NewValidator()
	designService := service.NewDesignService(mockDesignRepo, mockVersionRepo, val)

	ctx := context.Background()
	userID := uuid.New()

	// Step 1: Create a design
	t.Run("Create Design", func(t *testing.T) {
		req := &models.CreateDesignRequest{
			UserID: userID,
			Name:   "Product Banner",
			CanvasJSON: models.JSONB{
				"version": "1.0",
				"width":   1920,
				"height":  1080,
				"objects": []interface{}{},
			},
		}

		design, err := designService.CreateDesign(ctx, req)
		if err != nil {
			t.Fatalf("Failed to create design: %v", err)
		}

		if design.ID == uuid.Nil {
			t.Error("Design ID should not be nil")
		}

		// Store for next steps
		mockDesignRepo.lastCreatedID = design.ID
	})

	// Step 2: Auto-save multiple times
	t.Run("Auto-Save Multiple Times", func(t *testing.T) {
		designID := mockDesignRepo.lastCreatedID

		for i := 1; i <= 5; i++ {
			req := &models.AutoSaveRequest{
				CanvasJSON: models.JSONB{
					"version": "1.0",
					"width":   1920,
					"height":  1080,
					"objects": []interface{}{
						map[string]interface{}{
							"type":  "rect",
							"id":    i,
							"x":     i * 10,
							"y":     i * 10,
							"width": 100,
							"height": 100,
						},
					},
				},
			}

			err := designService.AutoSave(ctx, designID, req)
			if err != nil {
				t.Fatalf("Auto-save %d failed: %v", i, err)
			}
		}

		// Verify versions were created
		versions, _, err := mockVersionRepo.ListByDesignID(ctx, designID, models.PaginationParams{Page: 1, Limit: 10})
		if err != nil {
			t.Fatalf("Failed to get versions: %v", err)
		}

		// Should have initial version + 5 auto-saves = 6 versions
		if len(versions) < 6 {
			t.Errorf("Expected at least 6 versions, got %d", len(versions))
		}
	})

	// Step 3: Update design name
	t.Run("Update Design Name", func(t *testing.T) {
		designID := mockDesignRepo.lastCreatedID
		newName := "Product Banner - Final"

		req := &models.UpdateDesignRequest{
			Name: &newName,
		}

		design, err := designService.UpdateDesign(ctx, designID, req)
		if err != nil {
			t.Fatalf("Failed to update design: %v", err)
		}

		if design.Name != newName {
			t.Errorf("Expected name %s, got %s", newName, design.Name)
		}
	})

	// Step 4: Duplicate design
	t.Run("Duplicate Design", func(t *testing.T) {
		originalID := mockDesignRepo.lastCreatedID

		duplicated, err := designService.DuplicateDesign(ctx, originalID, userID)
		if err != nil {
			t.Fatalf("Failed to duplicate design: %v", err)
		}

		if duplicated.ID == originalID {
			t.Error("Duplicate should have different ID")
		}

		if duplicated.Name != "Product Banner - Final (Copy)" {
			t.Errorf("Unexpected duplicate name: %s", duplicated.Name)
		}
	})

	// Step 5: Get version history
	t.Run("Get Version History", func(t *testing.T) {
		designID := mockDesignRepo.lastCreatedID

		response, err := designService.GetVersionHistory(ctx, designID, models.PaginationParams{Page: 1, Limit: 10})
		if err != nil {
			t.Fatalf("Failed to get version history: %v", err)
		}

		if response.TotalCount < 1 {
			t.Error("Should have version history")
		}
	})

	// Step 6: Soft delete
	t.Run("Soft Delete Design", func(t *testing.T) {
		designID := mockDesignRepo.lastCreatedID

		err := designService.DeleteDesign(ctx, designID)
		if err != nil {
			t.Fatalf("Failed to delete design: %v", err)
		}

		// Try to get deleted design (should fail)
		_, err = designService.GetDesign(ctx, designID)
		if err == nil {
			t.Error("Should not be able to get deleted design")
		}
	})
}

// TestTemplateWorkflow tests template creation and usage
func TestTemplateWorkflow(t *testing.T) {
	mockTemplateRepo := newMockTemplateRepo()
	mockDesignRepo := newMockDesignRepo()
	val := validator.NewValidator()
	templateService := service.NewTemplateService(mockTemplateRepo, mockDesignRepo, val)

	ctx := context.Background()

	// Step 1: Create template
	t.Run("Create Template", func(t *testing.T) {
		req := &models.CreateTemplateRequest{
			Name:     "Business Card Template",
			Category: stringPtr("business"),
			CanvasJSON: models.JSONB{
				"version": "1.0",
				"width":   1050,
				"height":  600,
				"objects": []interface{}{
					map[string]interface{}{
						"type": "rect",
						"fill": "#2C3E50",
					},
				},
			},
			IsPublic: true,
		}

		template, err := templateService.CreateTemplate(ctx, req)
		if err != nil {
			t.Fatalf("Failed to create template: %v", err)
		}

		if template.ID == uuid.Nil {
			t.Error("Template ID should not be nil")
		}

		mockTemplateRepo.lastCreatedID = template.ID
	})

	// Step 2: List templates
	t.Run("List Templates", func(t *testing.T) {
		response, err := templateService.ListTemplates(ctx, "", models.PaginationParams{Page: 1, Limit: 10})
		if err != nil {
			t.Fatalf("Failed to list templates: %v", err)
		}

		if response.TotalCount < 1 {
			t.Error("Should have at least one template")
		}
	})

	// Step 3: Filter by category
	t.Run("Filter Templates by Category", func(t *testing.T) {
		response, err := templateService.ListTemplates(ctx, "business", models.PaginationParams{Page: 1, Limit: 10})
		if err != nil {
			t.Fatalf("Failed to filter templates: %v", err)
		}

		if response.TotalCount < 1 {
			t.Error("Should have business templates")
		}
	})

	// Step 4: Get specific template
	t.Run("Get Template", func(t *testing.T) {
		templateID := mockTemplateRepo.lastCreatedID

		template, err := templateService.GetTemplate(ctx, templateID)
		if err != nil {
			t.Fatalf("Failed to get template: %v", err)
		}

		if template.Name != "Business Card Template" {
			t.Errorf("Unexpected template name: %s", template.Name)
		}
	})
}

// TestDesignToTemplateConversion tests converting a design to a template
func TestDesignToTemplateConversion(t *testing.T) {
	mockDesignRepo := newMockDesignRepo()
	mockVersionRepo := newMockVersionRepo()
	mockTemplateRepo := newMockTemplateRepo()
	val := validator.NewValidator()

	designService := service.NewDesignService(mockDesignRepo, mockVersionRepo, val)
	templateService := service.NewTemplateService(mockTemplateRepo, mockDesignRepo, val)

	ctx := context.Background()
	userID := uuid.New()

	// Create a design
	designReq := &models.CreateDesignRequest{
		UserID: userID,
		Name:   "My Cool Design",
		CanvasJSON: models.JSONB{
			"version": "1.0",
			"objects": []interface{}{},
		},
	}

	design, err := designService.CreateDesign(ctx, designReq)
	if err != nil {
		t.Fatalf("Failed to create design: %v", err)
	}

	// Convert to template
	category := "custom"
	template, err := templateService.ConvertDesignToTemplate(ctx, design.ID, "Cool Design Template", &category, true)
	if err != nil {
		t.Fatalf("Failed to convert design to template: %v", err)
	}

	if template.ID == uuid.Nil {
		t.Error("Template ID should not be nil")
	}

	if template.Name != "Cool Design Template" {
		t.Errorf("Unexpected template name: %s", template.Name)
	}

	if *template.Category != category {
		t.Errorf("Unexpected category: %s", *template.Category)
	}
}

// TestPaginationWorkflow tests pagination across different endpoints
func TestPaginationWorkflow(t *testing.T) {
	mockDesignRepo := newMockDesignRepo()
	mockVersionRepo := newMockVersionRepo()
	val := validator.NewValidator()
	designService := service.NewDesignService(mockDesignRepo, mockVersionRepo, val)

	ctx := context.Background()
	userID := uuid.New()

	// Create 25 designs
	for i := 1; i <= 25; i++ {
		req := &models.CreateDesignRequest{
			UserID: userID,
			Name:   "Design " + string(rune(i)),
			CanvasJSON: models.JSONB{
				"version": "1.0",
				"objects": []interface{}{},
			},
		}

		_, err := designService.CreateDesign(ctx, req)
		if err != nil {
			t.Fatalf("Failed to create design %d: %v", i, err)
		}
	}

	tests := []struct {
		name       string
		page       int
		limit      int
		wantCount  int
		wantPages  int
	}{
		{"First page", 1, 10, 10, 3},
		{"Second page", 2, 10, 10, 3},
		{"Third page", 3, 10, 5, 3},
		{"Large page size", 1, 50, 25, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pagination := models.PaginationParams{Page: tt.page, Limit: tt.limit}
			designs, totalCount, err := mockDesignRepo.ListByUserID(ctx, userID, pagination)

			if err != nil {
				t.Fatalf("Failed to list designs: %v", err)
			}

			if len(designs) != tt.wantCount {
				t.Errorf("Expected %d designs, got %d", tt.wantCount, len(designs))
			}

			expectedPages := int(totalCount) / tt.limit
			if int(totalCount)%tt.limit != 0 {
				expectedPages++
			}

			if expectedPages != tt.wantPages {
				t.Errorf("Expected %d pages, got %d", tt.wantPages, expectedPages)
			}
		})
	}
}

// Helper functions and mocks
func stringPtr(s string) *string {
	return &s
}

func newMockDesignRepo() *MockDesignRepo {
	return &MockDesignRepo{
		designs: make(map[uuid.UUID]*models.Design),
	}
}

func newMockVersionRepo() *MockVersionRepo {
	return &MockVersionRepo{
		versions:       make(map[uuid.UUID][]*models.DesignVersion),
		versionCounter: make(map[uuid.UUID]int),
	}
}

func newMockTemplateRepo() *MockTemplateRepo {
	return &MockTemplateRepo{
		templates: make(map[uuid.UUID]*models.Template),
	}
}

// Mock implementations
type MockDesignRepo struct {
	designs       map[uuid.UUID]*models.Design
	lastCreatedID uuid.UUID
}

func (m *MockDesignRepo) Create(ctx context.Context, design *models.Design) error {
	design.ID = uuid.New()
	m.designs[design.ID] = design
	m.lastCreatedID = design.ID
	return nil
}

func (m *MockDesignRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.Design, error) {
	design, ok := m.designs[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return design, nil
}

func (m *MockDesignRepo) Update(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error {
	design, ok := m.designs[id]
	if !ok {
		return repository.ErrNotFound
	}
	if name, ok := updates["name"].(string); ok {
		design.Name = name
	}
	if canvasJSON, ok := updates["canvas_json"].(models.JSONB); ok {
		design.CanvasJSON = canvasJSON
	}
	return nil
}

func (m *MockDesignRepo) SoftDelete(ctx context.Context, id uuid.UUID) error {
	design, ok := m.designs[id]
	if !ok {
		return repository.ErrNotFound
	}
	design.IsDeleted = true
	return nil
}

func (m *MockDesignRepo) Duplicate(ctx context.Context, originalID uuid.UUID, userID uuid.UUID) (*models.Design, error) {
	original, ok := m.designs[originalID]
	if !ok {
		return nil, repository.ErrNotFound
	}

	newDesign := &models.Design{
		ID:         uuid.New(),
		UserID:     userID,
		Name:       original.Name + " (Copy)",
		CanvasJSON: original.CanvasJSON,
	}
	m.designs[newDesign.ID] = newDesign
	return newDesign, nil
}

func (m *MockDesignRepo) ListByUserID(ctx context.Context, userID uuid.UUID, pagination models.PaginationParams) ([]*models.Design, int64, error) {
	var results []*models.Design
	for _, design := range m.designs {
		if design.UserID == userID && !design.IsDeleted {
			results = append(results, design)
		}
	}

	totalCount := int64(len(results))
	start := (pagination.Page - 1) * pagination.Limit
	end := start + pagination.Limit

	if start > len(results) {
		return []*models.Design{}, totalCount, nil
	}
	if end > len(results) {
		end = len(results)
	}

	return results[start:end], totalCount, nil
}

type MockVersionRepo struct {
	versions       map[uuid.UUID][]*models.DesignVersion
	versionCounter map[uuid.UUID]int
}

func (m *MockVersionRepo) Create(ctx context.Context, version *models.DesignVersion) error {
	version.ID = uuid.New()
	m.versions[version.DesignID] = append(m.versions[version.DesignID], version)
	return nil
}

func (m *MockVersionRepo) GetLatestVersionNumber(ctx context.Context, designID uuid.UUID) (int, error) {
	count := m.versionCounter[designID]
	m.versionCounter[designID] = count + 1
	return count, nil
}

func (m *MockVersionRepo) ListByDesignID(ctx context.Context, designID uuid.UUID, pagination models.PaginationParams) ([]*models.DesignVersion, int64, error) {
	versions := m.versions[designID]
	return versions, int64(len(versions)), nil
}

func (m *MockVersionRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.DesignVersion, error) {
	return nil, nil
}

type MockTemplateRepo struct {
	templates     map[uuid.UUID]*models.Template
	lastCreatedID uuid.UUID
}

func (m *MockTemplateRepo) Create(ctx context.Context, template *models.Template) error {
	template.ID = uuid.New()
	m.templates[template.ID] = template
	m.lastCreatedID = template.ID
	return nil
}

func (m *MockTemplateRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.Template, error) {
	template, ok := m.templates[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return template, nil
}

func (m *MockTemplateRepo) List(ctx context.Context, category string, pagination models.PaginationParams) ([]*models.Template, int64, error) {
	var results []*models.Template
	for _, template := range m.templates {
		if template.IsPublic && (category == "" || (template.Category != nil && *template.Category == category)) {
			results = append(results, template)
		}
	}
	return results, int64(len(results)), nil
}

func (m *MockTemplateRepo) Delete(ctx context.Context, id uuid.UUID) error {
	delete(m.templates, id)
	return nil
}
