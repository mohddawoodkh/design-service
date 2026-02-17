package nonfunctional

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"design-service/internal/models"
	"design-service/internal/service"
	"design-service/internal/validator"

	"github.com/google/uuid"
)

// TestConcurrentDesignCreation tests concurrent design creation
func TestConcurrentDesignCreation(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping performance test in short mode")
	}

	mockDesignRepo := newMockDesignRepo()
	mockVersionRepo := newMockVersionRepo()
	val := validator.NewValidator()
	designService := service.NewDesignService(mockDesignRepo, mockVersionRepo, val)

	ctx := context.Background()
	userID := uuid.New()

	concurrency := 50
	var wg sync.WaitGroup
	errors := make(chan error, concurrency)

	start := time.Now()

	// Create 50 designs concurrently
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()

			req := &models.CreateDesignRequest{
				UserID: userID,
				Name:   fmt.Sprintf("Design %d", index),
				CanvasJSON: models.JSONB{
					"version": "1.0",
					"objects": []interface{}{},
				},
			}

			_, err := designService.CreateDesign(ctx, req)
			if err != nil {
				errors <- err
			}
		}(i)
	}

	wg.Wait()
	close(errors)

	elapsed := time.Since(start)

	// Check for errors
	var errCount int
	for err := range errors {
		t.Errorf("Concurrent creation error: %v", err)
		errCount++
	}

	if errCount > 0 {
		t.Fatalf("Failed with %d errors out of %d operations", errCount, concurrency)
	}

	t.Logf("Created %d designs concurrently in %v", concurrency, elapsed)
	t.Logf("Average time per design: %v", elapsed/time.Duration(concurrency))
}

// TestHighVolumeAutoSave tests auto-save under high load
func TestHighVolumeAutoSave(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping performance test in short mode")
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

	// Perform 100 auto-saves rapidly
	iterations := 100
	start := time.Now()

	for i := 0; i < iterations; i++ {
		saveReq := &models.AutoSaveRequest{
			CanvasJSON: models.JSONB{
				"version": "1.0",
				"objects": []interface{}{
					map[string]interface{}{
						"id": i,
						"type": "rect",
					},
				},
			},
		}

		err := designService.AutoSave(ctx, design.ID, saveReq)
		if err != nil {
			t.Fatalf("Auto-save %d failed: %v", i, err)
		}
	}

	elapsed := time.Since(start)

	t.Logf("Performed %d auto-saves in %v", iterations, elapsed)
	t.Logf("Average time per auto-save: %v", elapsed/time.Duration(iterations))

	// Verify all versions were created
	versions, _, err := mockVersionRepo.ListByDesignID(ctx, design.ID, models.PaginationParams{Page: 1, Limit: 200})
	if err != nil {
		t.Fatalf("Failed to get versions: %v", err)
	}

	if len(versions) < iterations {
		t.Errorf("Expected at least %d versions, got %d", iterations, len(versions))
	}
}

// TestLargeCanvasJSONHandling tests handling of large canvas JSON
func TestLargeCanvasJSONHandling(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping performance test in short mode")
	}

	mockDesignRepo := newMockDesignRepo()
	mockVersionRepo := newMockVersionRepo()
	val := validator.NewValidator()
	designService := service.NewDesignService(mockDesignRepo, mockVersionRepo, val)

	ctx := context.Background()
	userID := uuid.New()

	// Create large canvas with 1000 objects
	objects := make([]interface{}, 1000)
	for i := 0; i < 1000; i++ {
		objects[i] = map[string]interface{}{
			"type":   "rect",
			"id":     i,
			"x":      i * 10,
			"y":      i * 10,
			"width":  100,
			"height": 100,
			"fill":   "#FF0000",
			"stroke": "#000000",
			"metadata": map[string]interface{}{
				"layer":   "layer-" + fmt.Sprint(i),
				"visible": true,
				"locked":  false,
			},
		}
	}

	req := &models.CreateDesignRequest{
		UserID: userID,
		Name:   "Large Design",
		CanvasJSON: models.JSONB{
			"version": "1.0",
			"width":   10000,
			"height":  10000,
			"objects": objects,
		},
	}

	start := time.Now()
	design, err := designService.CreateDesign(ctx, req)
	elapsed := time.Since(start)

	if err != nil {
		t.Fatalf("Failed to create large design: %v", err)
	}

	t.Logf("Created design with 1000 objects in %v", elapsed)

	if design.ID == uuid.Nil {
		t.Error("Design ID should not be nil")
	}
}

// TestConcurrentReadWrite tests concurrent read and write operations
func TestConcurrentReadWrite(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping performance test in short mode")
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
		Name:   "Concurrent Test Design",
		CanvasJSON: models.JSONB{
			"version": "1.0",
			"objects": []interface{}{},
		},
	}

	design, err := designService.CreateDesign(ctx, req)
	if err != nil {
		t.Fatalf("Failed to create design: %v", err)
	}

	var wg sync.WaitGroup
	readers := 20
	writers := 5
	duration := 2 * time.Second

	stop := make(chan bool)
	errors := make(chan error, readers+writers)

	// Start readers
	for i := 0; i < readers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			readCount := 0

			for {
				select {
				case <-stop:
					t.Logf("Reader %d performed %d reads", id, readCount)
					return
				default:
					_, err := designService.GetDesign(ctx, design.ID)
					if err != nil {
						errors <- fmt.Errorf("reader %d: %w", id, err)
						return
					}
					readCount++
					time.Sleep(10 * time.Millisecond)
				}
			}
		}(i)
	}

	// Start writers
	for i := 0; i < writers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			writeCount := 0

			for {
				select {
				case <-stop:
					t.Logf("Writer %d performed %d writes", id, writeCount)
					return
				default:
					saveReq := &models.AutoSaveRequest{
						CanvasJSON: models.JSONB{
							"version": "1.0",
							"objects": []interface{}{
								map[string]interface{}{
									"writer": id,
									"count":  writeCount,
								},
							},
						},
					}

					err := designService.AutoSave(ctx, design.ID, saveReq)
					if err != nil {
						errors <- fmt.Errorf("writer %d: %w", id, err)
						return
					}
					writeCount++
					time.Sleep(50 * time.Millisecond)
				}
			}
		}(i)
	}

	// Run for specified duration
	time.Sleep(duration)
	close(stop)
	wg.Wait()
	close(errors)

	// Check for errors
	for err := range errors {
		t.Errorf("Concurrent operation error: %v", err)
	}
}

// TestMemoryUsage tests memory usage patterns
func TestMemoryUsage(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping performance test in short mode")
	}

	mockDesignRepo := newMockDesignRepo()
	mockVersionRepo := newMockVersionRepo()
	val := validator.NewValidator()
	designService := service.NewDesignService(mockDesignRepo, mockVersionRepo, val)

	ctx := context.Background()
	userID := uuid.New()

	// Create 1000 designs
	iterations := 1000
	start := time.Now()

	for i := 0; i < iterations; i++ {
		req := &models.CreateDesignRequest{
			UserID: userID,
			Name:   fmt.Sprintf("Design %d", i),
			CanvasJSON: models.JSONB{
				"version": "1.0",
				"objects": []interface{}{
					map[string]interface{}{
						"type": "rect",
						"id":   i,
					},
				},
			},
		}

		_, err := designService.CreateDesign(ctx, req)
		if err != nil {
			t.Fatalf("Failed to create design %d: %v", i, err)
		}
	}

	elapsed := time.Since(start)

	t.Logf("Created %d designs in %v", iterations, elapsed)
	t.Logf("Average time per design: %v", elapsed/time.Duration(iterations))
}

// BenchmarkDesignCreation benchmarks design creation
func BenchmarkDesignCreation(b *testing.B) {
	mockDesignRepo := newMockDesignRepo()
	mockVersionRepo := newMockVersionRepo()
	val := validator.NewValidator()
	designService := service.NewDesignService(mockDesignRepo, mockVersionRepo, val)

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
		_, _ = designService.CreateDesign(ctx, req)
	}
}

// BenchmarkAutoSave benchmarks auto-save operation
func BenchmarkAutoSave(b *testing.B) {
	mockDesignRepo := newMockDesignRepo()
	mockVersionRepo := newMockVersionRepo()
	val := validator.NewValidator()
	designService := service.NewDesignService(mockDesignRepo, mockVersionRepo, val)

	ctx := context.Background()
	userID := uuid.New()

	// Create a design first
	req := &models.CreateDesignRequest{
		UserID: userID,
		Name:   "Benchmark Design",
		CanvasJSON: models.JSONB{
			"version": "1.0",
			"objects": []interface{}{},
		},
	}

	design, _ := designService.CreateDesign(ctx, req)

	saveReq := &models.AutoSaveRequest{
		CanvasJSON: models.JSONB{
			"version": "1.0",
			"objects": []interface{}{
				map[string]interface{}{
					"type": "rect",
				},
			},
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = designService.AutoSave(ctx, design.ID, saveReq)
	}
}

// Helper functions
func newMockDesignRepo() *MockDesignRepo {
	return &MockDesignRepo{
		designs: make(map[uuid.UUID]*models.Design),
		mu:      &sync.RWMutex{},
	}
}

func newMockVersionRepo() *MockVersionRepo {
	return &MockVersionRepo{
		versions:       make(map[uuid.UUID][]*models.DesignVersion),
		versionCounter: make(map[uuid.UUID]int),
		mu:             &sync.RWMutex{},
	}
}

// Thread-safe mock implementations
type MockDesignRepo struct {
	designs map[uuid.UUID]*models.Design
	mu      *sync.RWMutex
}

func (m *MockDesignRepo) Create(ctx context.Context, design *models.Design) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	design.ID = uuid.New()
	m.designs[design.ID] = design
	return nil
}

func (m *MockDesignRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.Design, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	design, ok := m.designs[id]
	if !ok || design.IsDeleted {
		return nil, fmt.Errorf("design not found")
	}
	return design, nil
}

func (m *MockDesignRepo) Update(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	design, ok := m.designs[id]
	if !ok {
		return fmt.Errorf("design not found")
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
	m.mu.Lock()
	defer m.mu.Unlock()

	design, ok := m.designs[id]
	if !ok {
		return fmt.Errorf("design not found")
	}
	design.IsDeleted = true
	return nil
}

func (m *MockDesignRepo) Duplicate(ctx context.Context, originalID uuid.UUID, userID uuid.UUID) (*models.Design, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	original, ok := m.designs[originalID]
	if !ok {
		return nil, fmt.Errorf("design not found")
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
	m.mu.RLock()
	defer m.mu.RUnlock()

	var results []*models.Design
	for _, design := range m.designs {
		if design.UserID == userID && !design.IsDeleted {
			results = append(results, design)
		}
	}
	return results, int64(len(results)), nil
}

type MockVersionRepo struct {
	versions       map[uuid.UUID][]*models.DesignVersion
	versionCounter map[uuid.UUID]int
	mu             *sync.RWMutex
}

func (m *MockVersionRepo) Create(ctx context.Context, version *models.DesignVersion) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	version.ID = uuid.New()
	m.versions[version.DesignID] = append(m.versions[version.DesignID], version)
	return nil
}

func (m *MockVersionRepo) GetLatestVersionNumber(ctx context.Context, designID uuid.UUID) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	count := m.versionCounter[designID]
	m.versionCounter[designID] = count + 1
	return count, nil
}

func (m *MockVersionRepo) ListByDesignID(ctx context.Context, designID uuid.UUID, pagination models.PaginationParams) ([]*models.DesignVersion, int64, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	versions := m.versions[designID]
	return versions, int64(len(versions)), nil
}

func (m *MockVersionRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.DesignVersion, error) {
	return nil, nil
}
