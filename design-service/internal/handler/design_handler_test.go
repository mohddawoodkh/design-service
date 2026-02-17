package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"design-service/internal/models"
	"design-service/internal/service"
	"design-service/internal/validator"

	"github.com/google/uuid"
)

// setupTestDesignHandler creates a test handler with mock dependencies
func setupTestDesignHandler() *DesignHandler {
	mockDesignRepo := &MockDesignRepository{
		designs: make(map[uuid.UUID]*models.Design),
	}
	mockVersionRepo := &MockVersionRepository{
		versions:       make(map[uuid.UUID][]*models.DesignVersion),
		versionCounter: make(map[uuid.UUID]int),
	}
	val := validator.NewValidator()

	designService := service.NewDesignService(mockDesignRepo, mockVersionRepo, val)
	return NewDesignHandler(designService)
}

// Mock implementations (same as service tests)
type MockDesignRepository struct {
	designs map[uuid.UUID]*models.Design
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
		return nil, errors.New("design not found")
	}
	return design, nil
}

func (m *MockDesignRepository) Update(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error {
	design, ok := m.designs[id]
	if !ok {
		return errors.New("design not found")
	}
	if name, ok := updates["name"].(string); ok {
		design.Name = name
	}
	return nil
}

func (m *MockDesignRepository) SoftDelete(ctx context.Context, id uuid.UUID) error {
	design, ok := m.designs[id]
	if !ok {
		return errors.New("design not found")
	}
	design.IsDeleted = true
	return nil
}

func (m *MockDesignRepository) Duplicate(ctx context.Context, originalID uuid.UUID, userID uuid.UUID) (*models.Design, error) {
	original, ok := m.designs[originalID]
	if !ok {
		return nil, errors.New("design not found")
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

func (m *MockDesignRepository) ListByUserID(ctx context.Context, userID uuid.UUID, pagination models.PaginationParams) ([]*models.Design, int64, error) {
	return nil, 0, nil
}

type MockVersionRepository struct {
	versions       map[uuid.UUID][]*models.DesignVersion
	versionCounter map[uuid.UUID]int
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
	return nil, nil
}

func TestDesignHandler_CreateDesign(t *testing.T) {
	handler := setupTestDesignHandler()

	tests := []struct {
		name           string
		requestBody    interface{}
		expectedStatus int
	}{
		{
			name: "valid create design request",
			requestBody: models.CreateDesignRequest{
				UserID: uuid.New(),
				Name:   "Test Design",
				CanvasJSON: models.JSONB{
					"version": "1.0",
					"objects": []interface{}{},
				},
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name:           "invalid JSON",
			requestBody:    "invalid json",
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, _ := json.Marshal(tt.requestBody)
			req := httptest.NewRequest(http.MethodPost, "/designs", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			handler.CreateDesign(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("CreateDesign() status = %v, want %v", w.Code, tt.expectedStatus)
			}
		})
	}
}

func TestDesignHandler_GetDesign(t *testing.T) {
	handler := setupTestDesignHandler()

	// Create a design first
	createReq := models.CreateDesignRequest{
		UserID: uuid.New(),
		Name:   "Test Design",
		CanvasJSON: models.JSONB{
			"version": "1.0",
			"objects": []interface{}{},
		},
	}
	body, _ := json.Marshal(createReq)
	createHTTPReq := httptest.NewRequest(http.MethodPost, "/designs", bytes.NewBuffer(body))
	createHTTPReq.Header.Set("Content-Type", "application/json")

	createW := httptest.NewRecorder()
	handler.CreateDesign(createW, createHTTPReq)

	var createdDesign models.Design
	json.NewDecoder(createW.Body).Decode(&createdDesign)

	tests := []struct {
		name           string
		path           string
		expectedStatus int
	}{
		{
			name:           "get existing design",
			path:           "/designs/" + createdDesign.ID.String(),
			expectedStatus: http.StatusOK,
		},
		{
			name:           "get non-existent design",
			path:           "/designs/" + uuid.New().String(),
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "invalid UUID",
			path:           "/designs/invalid-uuid",
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			w := httptest.NewRecorder()

			handler.GetDesign(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("GetDesign() status = %v, want %v, body = %s", w.Code, tt.expectedStatus, w.Body.String())
			}
		})
	}
}

func TestDesignHandler_UpdateDesign(t *testing.T) {
	handler := setupTestDesignHandler()

	// Create a design first
	createReq := models.CreateDesignRequest{
		UserID: uuid.New(),
		Name:   "Original Design",
		CanvasJSON: models.JSONB{
			"version": "1.0",
			"objects": []interface{}{},
		},
	}
	body, _ := json.Marshal(createReq)
	createHTTPReq := httptest.NewRequest(http.MethodPost, "/designs", bytes.NewBuffer(body))
	createHTTPReq.Header.Set("Content-Type", "application/json")

	createW := httptest.NewRecorder()
	handler.CreateDesign(createW, createHTTPReq)

	var createdDesign models.Design
	json.NewDecoder(createW.Body).Decode(&createdDesign)

	tests := []struct {
		name           string
		path           string
		requestBody    interface{}
		expectedStatus int
	}{
		{
			name: "valid update",
			path: "/designs/" + createdDesign.ID.String(),
			requestBody: models.UpdateDesignRequest{
				Name: stringPtr("Updated Design"),
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "invalid JSON",
			path:           "/designs/" + createdDesign.ID.String(),
			requestBody:    "invalid",
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, _ := json.Marshal(tt.requestBody)
			req := httptest.NewRequest(http.MethodPut, tt.path, bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			handler.UpdateDesign(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("UpdateDesign() status = %v, want %v", w.Code, tt.expectedStatus)
			}
		})
	}
}

func TestDesignHandler_DeleteDesign(t *testing.T) {
	handler := setupTestDesignHandler()

	// Create a design first
	createReq := models.CreateDesignRequest{
		UserID: uuid.New(),
		Name:   "Test Design",
		CanvasJSON: models.JSONB{
			"version": "1.0",
			"objects": []interface{}{},
		},
	}
	body, _ := json.Marshal(createReq)
	createHTTPReq := httptest.NewRequest(http.MethodPost, "/designs", bytes.NewBuffer(body))
	createHTTPReq.Header.Set("Content-Type", "application/json")

	createW := httptest.NewRecorder()
	handler.CreateDesign(createW, createHTTPReq)

	var createdDesign models.Design
	json.NewDecoder(createW.Body).Decode(&createdDesign)

	req := httptest.NewRequest(http.MethodDelete, "/designs/"+createdDesign.ID.String(), nil)
	w := httptest.NewRecorder()

	handler.DeleteDesign(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("DeleteDesign() status = %v, want %v", w.Code, http.StatusOK)
	}
}

// Helper functions
func stringPtr(s string) *string {
	return &s
}
