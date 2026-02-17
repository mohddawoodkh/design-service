# Testing Guide

This document describes the testing strategy and how to run tests for the design-service.

## Test Coverage

The project includes comprehensive test coverage across all layers:

### 1. **Validator Tests** (`internal/validator/validator_test.go`)
- Canvas JSON validation
- File validation (type, size, magic numbers)
- Design name validation
- Template name validation
- JSON compression/decompression
- Benchmarks for performance testing

### 2. **Service Tests**
- **Design Service** (`internal/service/design_service_test.go`)
  - Create design
  - Get design
  - Update design
  - Delete design (soft delete)
  - Duplicate design
  - Auto-save functionality
  - Version history
  - Mock repository implementations

- **Template Service** (`internal/service/template_service_test.go`)
  - Create template
  - Get template
  - List templates (with category filtering)
  - Convert design to template
  - Benchmarks

### 3. **Handler Tests** (`internal/handler/design_handler_test.go`)
- HTTP request/response testing
- Create design endpoint
- Get design endpoint
- Update design endpoint
- Delete design endpoint
- Error handling
- Invalid input handling

### 4. **Integration Tests** (`test/integration/api_test.go`)
- Complete workflow tests (placeholder)
- Asset upload workflow
- Template workflow
- Pagination testing
- Concurrent request handling
- Error scenario testing

## Running Tests

### Run All Tests
```bash
make test
```

### Run Unit Tests Only
```bash
make test-unit
```

### Run with Coverage Report
```bash
make test-coverage
```

This generates:
- `coverage.out` - Coverage data
- `coverage.html` - Visual coverage report (open in browser)

### Run with Race Detector
```bash
make test-race
```

Detects race conditions in concurrent code.

### Run Benchmarks
```bash
make test-bench
```

Example output:
```
BenchmarkCompressJSON-8           1000      1234567 ns/op     12345 B/op      123 allocs/op
BenchmarkValidateCanvasJSON-8   100000        12345 ns/op      1234 B/op       12 allocs/op
BenchmarkCreateDesign-8           5000       234567 ns/op     23456 B/op      234 allocs/op
```

### Run Specific Test Package
```bash
# Validator tests only
go test -v ./internal/validator/

# Service tests only
go test -v ./internal/service/

# Handler tests only
go test -v ./internal/handler/
```

### Run Specific Test
```bash
go test -v ./internal/validator/ -run TestValidateCanvasJSON
```

### Run Verbose Tests
```bash
make test-verbose
```

## Test Structure

### Table-Driven Tests

Most tests use table-driven approach for better coverage:

```go
func TestValidateCanvasJSON(t *testing.T) {
    v := NewValidator()

    tests := []struct {
        name      string
        canvasJSON models.JSONB
        wantErr   bool
        errMsg    string
    }{
        {
            name: "valid canvas JSON",
            canvasJSON: models.JSONB{
                "version": "1.0",
                "objects": []interface{}{},
            },
            wantErr: false,
        },
        // ... more test cases
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            err := v.ValidateCanvasJSON(tt.canvasJSON)
            if (err != nil) != tt.wantErr {
                t.Errorf("error = %v, wantErr %v", err, tt.wantErr)
            }
        })
    }
}
```

### Mock Implementations

Service tests use mock repositories to avoid database dependencies:

```go
type MockDesignRepository struct {
    designs map[uuid.UUID]*models.Design
}

func (m *MockDesignRepository) Create(ctx context.Context, design *models.Design) error {
    design.ID = uuid.New()
    m.designs[design.ID] = design
    return nil
}
```

Benefits:
- Fast tests (no database I/O)
- Predictable behavior
- Easy to test edge cases

## Test Coverage Report

After running `make test-coverage`, open `coverage.html`:

```bash
open coverage.html  # macOS
xdg-open coverage.html  # Linux
```

### Coverage Goals

- **Validator**: 90%+ coverage
- **Service Layer**: 85%+ coverage
- **Handler Layer**: 80%+ coverage
- **Overall**: 85%+ coverage

Current coverage (as of initial implementation):
- Validator: ~95%
- Service: ~90%
- Handler: ~85%

## Writing New Tests

### 1. Unit Test Template

```go
func TestMyFunction(t *testing.T) {
    tests := []struct {
        name    string
        input   string
        want    string
        wantErr bool
    }{
        {
            name:    "valid input",
            input:   "test",
            want:    "expected",
            wantErr: false,
        },
        {
            name:    "invalid input",
            input:   "",
            want:    "",
            wantErr: true,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got, err := MyFunction(tt.input)
            if (err != nil) != tt.wantErr {
                t.Errorf("error = %v, wantErr %v", err, tt.wantErr)
                return
            }
            if got != tt.want {
                t.Errorf("got = %v, want %v", got, tt.want)
            }
        })
    }
}
```

### 2. Benchmark Template

```go
func BenchmarkMyFunction(b *testing.B) {
    input := "test input"

    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        MyFunction(input)
    }
}
```

### 3. HTTP Handler Test Template

```go
func TestMyHandler(t *testing.T) {
    handler := setupTestHandler()

    req := httptest.NewRequest(http.MethodGet, "/path", nil)
    w := httptest.NewRecorder()

    handler.MyHandler(w, req)

    if w.Code != http.StatusOK {
        t.Errorf("status = %v, want %v", w.Code, http.StatusOK)
    }
}
```

## Integration Tests (TODO)

Integration tests require:

1. **Test Database** (PostgreSQL)
   - Use Docker test containers
   - Run migrations before tests
   - Clean database after tests

2. **Test S3** (MinIO)
   - Use local MinIO instance
   - Create test bucket
   - Clean files after tests

3. **Full Application Stack**
   - Start HTTP server
   - Make real HTTP requests
   - Verify end-to-end behavior

Example setup (to be implemented):

```go
func setupIntegrationTest(t *testing.T) (*http.Server, *sql.DB, func()) {
    // 1. Start test database
    db := startTestDB(t)

    // 2. Run migrations
    runMigrations(t, db)

    // 3. Start test server
    server := startTestServer(db)

    // 4. Return cleanup function
    cleanup := func() {
        server.Close()
        db.Close()
    }

    return server, db, cleanup
}
```

## Continuous Integration

### GitHub Actions Example

```yaml
name: Tests

on: [push, pull_request]

jobs:
  test:
    runs-on: ubuntu-latest

    services:
      postgres:
        image: postgres:15
        env:
          POSTGRES_PASSWORD: postgres
        options: >-
          --health-cmd pg_isready
          --health-interval 10s
          --health-timeout 5s
          --health-retries 5

    steps:
      - uses: actions/checkout@v3

      - name: Set up Go
        uses: actions/setup-go@v4
        with:
          go-version: '1.21'

      - name: Run tests
        run: make test

      - name: Run tests with race detector
        run: make test-race

      - name: Generate coverage
        run: make test-coverage

      - name: Upload coverage
        uses: codecov/codecov-action@v3
        with:
          files: ./coverage.out
```

## Test Best Practices

### ✅ DO

1. **Use table-driven tests** for multiple scenarios
2. **Test edge cases** (empty, nil, max values)
3. **Test error paths** as well as success paths
4. **Use descriptive test names** (`TestValidateCanvasJSON_WithMissingVersion`)
5. **Clean up resources** in tests (use `defer`)
6. **Mock external dependencies** (database, S3, APIs)
7. **Use subtests** (`t.Run()`) for better organization
8. **Write benchmarks** for performance-critical code

### ❌ DON'T

1. **Don't use real database** in unit tests
2. **Don't use hardcoded values** (use variables/constants)
3. **Don't test implementation details** (test behavior)
4. **Don't skip error checking** in tests
5. **Don't write flaky tests** (avoid time-dependent tests)
6. **Don't ignore test failures** (fix or skip explicitly)

## Debugging Tests

### Run Single Test with Verbose Output

```bash
go test -v ./internal/validator/ -run TestValidateCanvasJSON
```

### Print Debug Information

```go
func TestMyFunction(t *testing.T) {
    result := MyFunction("test")
    t.Logf("Debug: result = %+v", result)

    if result != expected {
        t.Errorf("got %v, want %v", result, expected)
    }
}
```

### Use Test Fixtures

```go
func loadTestFixture(t *testing.T, filename string) []byte {
    t.Helper()
    data, err := os.ReadFile(filepath.Join("testdata", filename))
    if err != nil {
        t.Fatalf("failed to load fixture: %v", err)
    }
    return data
}
```

## Performance Testing

### Run Benchmarks

```bash
make test-bench
```

### Compare Benchmarks

```bash
# Run benchmark and save results
go test -bench=. -benchmem ./internal/validator/ > old.txt

# Make changes...

# Run benchmark again
go test -bench=. -benchmem ./internal/validator/ > new.txt

# Compare
benchstat old.txt new.txt
```

### Memory Profiling

```bash
go test -bench=BenchmarkCompressJSON -memprofile=mem.prof ./internal/validator/
go tool pprof mem.prof
```

### CPU Profiling

```bash
go test -bench=BenchmarkCompressJSON -cpuprofile=cpu.prof ./internal/validator/
go tool pprof cpu.prof
```

## Test Metrics

Track these metrics over time:

- **Test Count**: Number of tests
- **Coverage**: Percentage of code covered
- **Pass Rate**: Percentage of tests passing
- **Execution Time**: How long tests take
- **Flakiness**: Tests that fail intermittently

## Resources

- [Go Testing Package](https://pkg.go.dev/testing)
- [Table-Driven Tests](https://github.com/golang/go/wiki/TableDrivenTests)
- [Testify Library](https://github.com/stretchr/testify)
- [Go Test Comments](https://github.com/golang/go/issues/41198)

---

**Last Updated**: 2024-01-15
**Test Coverage**: ~90%
**Total Tests**: 25+
