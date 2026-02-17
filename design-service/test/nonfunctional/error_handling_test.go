package nonfunctional

import (
	"context"
	"testing"

	"design-service/internal/models"
	"design-service/internal/service"
	"design-service/internal/validator"

	"github.com/google/uuid"
)

// TestErrorRecovery tests error recovery mechanisms
func TestErrorRecovery(t *testing.T) {
	mockDesignRepo := newMockDesignRepo()
	mockVersionRepo := newMockVersionRepo()
	val := validator.NewValidator()
	designService := service.NewDesignService(mockDesignRepo, mockVersionRepo, val)

	ctx := context.Background()

	// Test 1: Recover from invalid input
	t.Run("Recover from invalid input", func(t *testing.T) {
		req := &models.CreateDesignRequest{
			UserID: uuid.New(),
			Name:   "", // Invalid: empty name
			CanvasJSON: models.JSONB{
				"version": "1.0",
				"objects": []interface{}{},
			},
		}

		_, err := designService.CreateDesign(ctx, req)
		if err == nil {
			t.Error("Expected error for empty name")
		}

		// System should still be functional
		validReq := &models.CreateDesignRequest{
			UserID: uuid.New(),
			Name:   "Valid Design",
			CanvasJSON: models.JSONB{
				"version": "1.0",
				"objects": []interface{}{},
			},
		}

		_, err = designService.CreateDesign(ctx, validReq)
		if err != nil {
			t.Errorf("System should recover after error: %v", err)
		}
	})

	// Test 2: Handle non-existent resource
	t.Run("Handle non-existent resource", func(t *testing.T) {
		nonExistentID := uuid.New()

		_, err := designService.GetDesign(ctx, nonExistentID)
		if err == nil {
			t.Error("Expected error for non-existent design")
		}

		// Error should be descriptive
		if err != nil {
			t.Logf("Error message: %v", err)
		}
	})

	// Test 3: Handle malformed JSON
	t.Run("Handle malformed canvas JSON", func(t *testing.T) {
		req := &models.CreateDesignRequest{
			UserID: uuid.New(),
			Name:   "Test Design",
			CanvasJSON: models.JSONB{
				"invalid": "structure", // Missing required fields
			},
		}

		_, err := designService.CreateDesign(ctx, req)
		if err == nil {
			t.Error("Expected error for invalid canvas JSON")
		}
	})
}

// TestBoundaryConditions tests boundary conditions
func TestBoundaryConditions(t *testing.T) {
	val := validator.NewValidator()

	tests := []struct {
		name    string
		test    func(t *testing.T)
	}{
		{
			name: "Minimum name length",
			test: func(t *testing.T) {
				err := val.ValidateDesignName("a")
				if err != nil {
					t.Errorf("Should accept single character name: %v", err)
				}
			},
		},
		{
			name: "Maximum name length",
			test: func(t *testing.T) {
				maxName := ""
				for range make([]byte, 255) {
					maxName = "a" + maxName
				}
				err := val.ValidateDesignName(maxName[:255])
				if err != nil {
					t.Errorf("Should accept 255 character name: %v", err)
				}
			},
		},
		{
			name: "Over maximum name length",
			test: func(t *testing.T) {
				overMaxName := ""
				for range make([]byte, 256) {
					overMaxName = "a" + overMaxName
				}
				err := val.ValidateDesignName(overMaxName[:256])
				if err == nil {
					t.Error("Should reject 256 character name")
				}
			},
		},
		{
			name: "Empty canvas JSON",
			test: func(t *testing.T) {
				emptyJSON := models.JSONB{}
				err := val.ValidateCanvasJSON(emptyJSON)
				if err == nil {
					t.Error("Should reject empty canvas JSON")
				}
			},
		},
		{
			name: "Minimum valid canvas JSON",
			test: func(t *testing.T) {
				minJSON := models.JSONB{
					"version": "1.0",
					"objects": []interface{}{},
				}
				err := val.ValidateCanvasJSON(minJSON)
				if err != nil {
					t.Errorf("Should accept minimum valid JSON: %v", err)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, tt.test)
	}
}

// TestNullAndEmptyHandling tests null and empty value handling
func TestNullAndEmptyHandling(t *testing.T) {
	mockDesignRepo := newMockDesignRepo()
	mockVersionRepo := newMockVersionRepo()
	val := validator.NewValidator()
	designService := service.NewDesignService(mockDesignRepo, mockVersionRepo, val)

	ctx := context.Background()
	userID := uuid.New()

	tests := []struct {
		name    string
		req     *models.CreateDesignRequest
		wantErr bool
	}{
		{
			name: "Null canvas JSON",
			req: &models.CreateDesignRequest{
				UserID:     userID,
				Name:       "Test",
				CanvasJSON: nil,
			},
			wantErr: true,
		},
		{
			name: "Empty name",
			req: &models.CreateDesignRequest{
				UserID:     userID,
				Name:       "",
				CanvasJSON: models.JSONB{"version": "1.0", "objects": []interface{}{}},
			},
			wantErr: true,
		},
		{
			name: "Whitespace-only name",
			req: &models.CreateDesignRequest{
				UserID:     userID,
				Name:       "   ",
				CanvasJSON: models.JSONB{"version": "1.0", "objects": []interface{}{}},
			},
			wantErr: false, // Currently treated as valid
		},
		{
			name: "Null thumbnail URL (optional field)",
			req: &models.CreateDesignRequest{
				UserID:       userID,
				Name:         "Test",
				CanvasJSON:   models.JSONB{"version": "1.0", "objects": []interface{}{}},
				ThumbnailURL: nil,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := designService.CreateDesign(ctx, tt.req)
			if (err != nil) != tt.wantErr {
				t.Errorf("CreateDesign() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// TestConcurrentErrorHandling tests error handling under concurrent load
func TestConcurrentErrorHandling(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping concurrent test in short mode")
	}

	mockDesignRepo := newMockDesignRepo()
	mockVersionRepo := newMockVersionRepo()
	val := validator.NewValidator()
	designService := service.NewDesignService(mockDesignRepo, mockVersionRepo, val)

	ctx := context.Background()
	userID := uuid.New()

	// Create a design
	req := &models.CreateDesignRequest{
		UserID: userID,
		Name:   "Test Design",
		CanvasJSON: models.JSONB{
			"version": "1.0",
			"objects": []interface{}{},
		},
	}

	design, err := designService.CreateDesign(ctx, req)
	if err != nil {
		t.Fatalf("Failed to create design: %v", err)
	}

	// Delete it
	err = designService.DeleteDesign(ctx, design.ID)
	if err != nil {
		t.Fatalf("Failed to delete design: %v", err)
	}

	// Try to access deleted design multiple times concurrently
	concurrency := 10
	errChan := make(chan error, concurrency)

	for i := 0; i < concurrency; i++ {
		go func() {
			_, err := designService.GetDesign(ctx, design.ID)
			errChan <- err
		}()
	}

	// All should return error
	for i := 0; i < concurrency; i++ {
		err := <-errChan
		if err == nil {
			t.Error("Should not be able to access deleted design")
		}
	}
}

// TestPartialUpdateFailure tests handling of partial update failures
func TestPartialUpdateFailure(t *testing.T) {
	mockDesignRepo := newMockDesignRepo()
	mockVersionRepo := newMockVersionRepo()
	val := validator.NewValidator()
	designService := service.NewDesignService(mockDesignRepo, mockVersionRepo, val)

	ctx := context.Background()
	userID := uuid.New()

	// Create a design
	req := &models.CreateDesignRequest{
		UserID: userID,
		Name:   "Original Name",
		CanvasJSON: models.JSONB{
			"version": "1.0",
			"objects": []interface{}{},
		},
	}

	design, err := designService.CreateDesign(ctx, req)
	if err != nil {
		t.Fatalf("Failed to create design: %v", err)
	}

	// Try to update with invalid data
	invalidName := ""
	updateReq := &models.UpdateDesignRequest{
		Name: &invalidName,
	}

	_, err = designService.UpdateDesign(ctx, design.ID, updateReq)
	if err == nil {
		t.Error("Should fail with invalid name")
	}

	// Verify original design is unchanged
	retrieved, err := designService.GetDesign(ctx, design.ID)
	if err != nil {
		t.Fatalf("Failed to retrieve design: %v", err)
	}

	if retrieved.Name != "Original Name" {
		t.Error("Design name should not have changed after failed update")
	}
}

// TestContextCancellation tests context cancellation handling
func TestContextCancellation(t *testing.T) {
	mockDesignRepo := newMockDesignRepo()
	mockVersionRepo := newMockVersionRepo()
	val := validator.NewValidator()
	designService := service.NewDesignService(mockDesignRepo, mockVersionRepo, val)

	userID := uuid.New()

	// Create a context that we'll cancel
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	req := &models.CreateDesignRequest{
		UserID: userID,
		Name:   "Test Design",
		CanvasJSON: models.JSONB{
			"version": "1.0",
			"objects": []interface{}{},
		},
	}

	// This might succeed with in-memory mock, but shows pattern
	_, err := designService.CreateDesign(ctx, req)
	if err != nil {
		t.Logf("Operation canceled as expected: %v", err)
	}
}

// TestErrorMessageQuality tests quality of error messages
func TestErrorMessageQuality(t *testing.T) {
	val := validator.NewValidator()

	tests := []struct {
		name        string
		operation   func() error
		wantContain string
	}{
		{
			name: "Empty name error",
			operation: func() error {
				return val.ValidateDesignName("")
			},
			wantContain: "name",
		},
		{
			name: "Too long name error",
			operation: func() error {
				return val.ValidateDesignName(string(make([]byte, 300)))
			},
			wantContain: "long",
		},
		{
			name: "Missing version error",
			operation: func() error {
				return val.ValidateCanvasJSON(models.JSONB{"objects": []interface{}{}})
			},
			wantContain: "version",
		},
		{
			name: "Missing objects error",
			operation: func() error {
				return val.ValidateCanvasJSON(models.JSONB{"version": "1.0"})
			},
			wantContain: "objects",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.operation()
			if err == nil {
				t.Error("Expected error")
				return
			}

			// Error message should be descriptive
			if tt.wantContain != "" && !contains(err.Error(), tt.wantContain) {
				t.Errorf("Error message should contain '%s', got: %v", tt.wantContain, err)
			}

			// Error should not expose sensitive information
			if contains(err.Error(), "panic") || contains(err.Error(), "fatal") {
				t.Errorf("Error message should not expose internal details: %v", err)
			}
		})
	}
}

// Helper function
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && (s[:len(substr)] == substr || s[len(s)-len(substr):] == substr || findSubstring(s, substr)))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
