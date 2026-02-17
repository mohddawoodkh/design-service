# Design Service

A production-ready microservice for design and asset management built with Go, following Clean Architecture principles.

## Features

- **Design Management**: Create, update, delete, and duplicate designs
- **Auto-save**: Automatic version control for design changes
- **Asset Management**: Upload and manage images and fonts to S3/MinIO
- **Template System**: Create and manage design templates
- **Version History**: Track all changes to designs
- **Clean Architecture**: Separation of concerns with handler → service → repository layers
- **Graceful Shutdown**: Proper handling of shutdown signals
- **Structured Logging**: Request logging with timing information
- **Docker Ready**: Full Docker Compose setup with PostgreSQL, MinIO, and Redis

## Architecture

```
design-service/
├── cmd/
│   └── main.go                 # Application entry point
├── internal/
│   ├── config/                 # Configuration management
│   ├── handler/                # HTTP handlers (presentation layer)
│   ├── service/                # Business logic layer
│   ├── repository/             # Data access layer
│   ├── models/                 # Domain models
│   ├── middleware/             # HTTP middleware
│   ├── storage/                # S3/MinIO integration
│   └── validator/              # Input validation
├── migrations/                 # Database migrations
├── Dockerfile                  # Docker configuration
├── docker-compose.yml          # Multi-container setup
├── Makefile                    # Build automation
└── README.md
```

## Tech Stack

- **Language**: Go 1.21
- **Database**: PostgreSQL 15
- **Storage**: MinIO (S3-compatible)
- **Cache**: Redis (optional)
- **HTTP**: Standard `net/http` (no frameworks)
- **Architecture**: Clean Architecture

## Prerequisites

- Go 1.21+ (for local development)
- Docker and Docker Compose (recommended)
- PostgreSQL 15+
- MinIO or S3

## Quick Start

### Using Docker Compose (Recommended)

1. **Clone and navigate to the project**:
   ```bash
   cd design-service
   ```

2. **Start all services**:
   ```bash
   make docker-up
   ```

3. **Run database migrations**:
   ```bash
   make migrate
   ```

4. **Check service health**:
   ```bash
   curl http://localhost:8080/health
   ```

The service will be available at:
- API: http://localhost:8080
- MinIO Console: http://localhost:9001 (minioadmin/minioadmin)
- PostgreSQL: localhost:5432

### Local Development

1. **Install dependencies**:
   ```bash
   make deps
   ```

2. **Set up environment variables**:
   ```bash
   cp .env.example .env
   # Edit .env with your configuration
   ```

3. **Start PostgreSQL and MinIO** (using Docker):
   ```bash
   docker-compose up -d postgres minio redis
   ```

4. **Run migrations**:
   ```bash
   psql -h localhost -U postgres -d design_service -f migrations/001_init.sql
   ```

5. **Run the service**:
   ```bash
   make run
   ```

## API Documentation

### Base URL
```
http://localhost:8080
```

### Common Headers
```
X-User-ID: <uuid>  # Required for most endpoints (in production, use JWT)
Content-Type: application/json
```

---

## Design Endpoints

### 1. Create Design

**POST** `/designs`

Creates a new design with initial canvas JSON.

**Request Body**:
```json
{
  "user_id": "550e8400-e29b-41d4-a716-446655440000",
  "name": "My Design",
  "canvas_json": {
    "version": "1.0",
    "objects": [
      {
        "type": "rect",
        "width": 100,
        "height": 100,
        "fill": "#FF0000"
      }
    ]
  },
  "thumbnail_url": "https://example.com/thumb.png"
}
```

**Response** (201 Created):
```json
{
  "id": "123e4567-e89b-12d3-a456-426614174000",
  "user_id": "550e8400-e29b-41d4-a716-446655440000",
  "name": "My Design",
  "canvas_json": {...},
  "thumbnail_url": "https://example.com/thumb.png",
  "is_deleted": false,
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

**cURL Example**:
```bash
curl -X POST http://localhost:8080/designs \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "My Design",
    "canvas_json": {
      "version": "1.0",
      "objects": []
    }
  }'
```

---

### 2. Get Design

**GET** `/designs/{id}`

Retrieves a specific design by ID.

**Response** (200 OK):
```json
{
  "id": "123e4567-e89b-12d3-a456-426614174000",
  "user_id": "550e8400-e29b-41d4-a716-446655440000",
  "name": "My Design",
  "canvas_json": {...},
  "thumbnail_url": "https://example.com/thumb.png",
  "is_deleted": false,
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

**cURL Example**:
```bash
curl http://localhost:8080/designs/123e4567-e89b-12d3-a456-426614174000
```

---

### 3. Update Design

**PUT** `/designs/{id}`

Updates a design. Creates a new version automatically.

**Request Body**:
```json
{
  "name": "Updated Design Name",
  "canvas_json": {
    "version": "1.0",
    "objects": [
      {
        "type": "circle",
        "radius": 50
      }
    ]
  }
}
```

**Response** (200 OK):
```json
{
  "id": "123e4567-e89b-12d3-a456-426614174000",
  "name": "Updated Design Name",
  ...
}
```

**cURL Example**:
```bash
curl -X PUT http://localhost:8080/designs/123e4567-e89b-12d3-a456-426614174000 \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Updated Design",
    "canvas_json": {
      "version": "1.0",
      "objects": []
    }
  }'
```

---

### 4. Auto-save Design

**PATCH** `/designs/{id}/autosave`

Auto-saves canvas JSON without full update. Creates a new version.

**Request Body**:
```json
{
  "canvas_json": {
    "version": "1.0",
    "objects": [...]
  }
}
```

**Response** (200 OK):
```json
{
  "message": "Design autosaved successfully"
}
```

**cURL Example**:
```bash
curl -X PATCH http://localhost:8080/designs/123e4567-e89b-12d3-a456-426614174000/autosave \
  -H "Content-Type: application/json" \
  -d '{
    "canvas_json": {
      "version": "1.0",
      "objects": []
    }
  }'
```

---

### 5. Delete Design

**DELETE** `/designs/{id}`

Soft deletes a design (sets is_deleted = true).

**Response** (200 OK):
```json
{
  "message": "Design deleted successfully"
}
```

**cURL Example**:
```bash
curl -X DELETE http://localhost:8080/designs/123e4567-e89b-12d3-a456-426614174000
```

---

### 6. Duplicate Design

**POST** `/designs/{id}/duplicate`

Creates a copy of an existing design.

**Headers**:
```
X-User-ID: <uuid>
```

**Response** (201 Created):
```json
{
  "id": "new-uuid",
  "name": "My Design (Copy)",
  ...
}
```

**cURL Example**:
```bash
curl -X POST http://localhost:8080/designs/123e4567-e89b-12d3-a456-426614174000/duplicate \
  -H "X-User-ID: 550e8400-e29b-41d4-a716-446655440000"
```

---

### 7. Get Version History

**GET** `/designs/{id}/versions?page=1&limit=10`

Retrieves version history for a design.

**Query Parameters**:
- `page` (optional, default: 1)
- `limit` (optional, default: 10, max: 100)

**Response** (200 OK):
```json
{
  "data": [
    {
      "id": "version-uuid",
      "design_id": "123e4567-e89b-12d3-a456-426614174000",
      "version_number": 3,
      "canvas_json": {...},
      "created_at": "2024-01-15T11:00:00Z"
    },
    {
      "id": "version-uuid-2",
      "design_id": "123e4567-e89b-12d3-a456-426614174000",
      "version_number": 2,
      "canvas_json": {...},
      "created_at": "2024-01-15T10:45:00Z"
    }
  ],
  "page": 1,
  "limit": 10,
  "total_count": 3,
  "total_pages": 1
}
```

**cURL Example**:
```bash
curl "http://localhost:8080/designs/123e4567-e89b-12d3-a456-426614174000/versions?page=1&limit=10"
```

---

## Asset Endpoints

### 8. Upload Asset

**POST** `/assets/upload`

Uploads an image or font file to S3/MinIO.

**Headers**:
```
X-User-ID: <uuid>
Content-Type: multipart/form-data
```

**Form Data**:
- `file`: The file to upload
- `type`: Asset type (`image` or `font`)

**Allowed Types**:
- **Images**: PNG, JPEG, JPG
- **Fonts**: TTF, OTF

**Size Limit**: 10MB

**Response** (201 Created):
```json
{
  "id": "asset-uuid",
  "user_id": "550e8400-e29b-41d4-a716-446655440000",
  "type": "image",
  "file_url": "http://minio:9000/design-assets/image/abc123.png",
  "file_size": 245678,
  "mime_type": "image/png",
  "created_at": "2024-01-15T10:30:00Z"
}
```

**cURL Example**:
```bash
curl -X POST http://localhost:8080/assets/upload \
  -H "X-User-ID: 550e8400-e29b-41d4-a716-446655440000" \
  -F "file=@/path/to/image.png" \
  -F "type=image"
```

---

### 9. Get Asset

**GET** `/assets/{id}`

Retrieves asset metadata by ID.

**Response** (200 OK):
```json
{
  "id": "asset-uuid",
  "user_id": "550e8400-e29b-41d4-a716-446655440000",
  "type": "image",
  "file_url": "http://minio:9000/design-assets/image/abc123.png",
  "file_size": 245678,
  "mime_type": "image/png",
  "created_at": "2024-01-15T10:30:00Z"
}
```

**cURL Example**:
```bash
curl http://localhost:8080/assets/asset-uuid
```

---

### 10. List Assets

**GET** `/assets?type=image&page=1&limit=10`

Lists assets for the authenticated user.

**Headers**:
```
X-User-ID: <uuid>
```

**Query Parameters**:
- `type` (optional): Filter by type (`image` or `font`)
- `page` (optional, default: 1)
- `limit` (optional, default: 10, max: 100)

**Response** (200 OK):
```json
{
  "data": [
    {
      "id": "asset-uuid-1",
      "type": "image",
      "file_url": "...",
      ...
    }
  ],
  "page": 1,
  "limit": 10,
  "total_count": 25,
  "total_pages": 3
}
```

**cURL Example**:
```bash
curl "http://localhost:8080/assets?type=image&page=1&limit=10" \
  -H "X-User-ID: 550e8400-e29b-41d4-a716-446655440000"
```

---

## Template Endpoints

### 11. Create Template

**POST** `/templates`

Creates a new template.

**Request Body**:
```json
{
  "name": "Business Card Template",
  "category": "business",
  "canvas_json": {
    "version": "1.0",
    "objects": [...]
  },
  "is_public": true,
  "preview_url": "https://example.com/preview.png"
}
```

**Response** (201 Created):
```json
{
  "id": "template-uuid",
  "name": "Business Card Template",
  "category": "business",
  "canvas_json": {...},
  "is_public": true,
  "preview_url": "https://example.com/preview.png",
  "created_at": "2024-01-15T10:30:00Z"
}
```

**cURL Example**:
```bash
curl -X POST http://localhost:8080/templates \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Business Card",
    "category": "business",
    "canvas_json": {
      "version": "1.0",
      "objects": []
    },
    "is_public": true
  }'
```

---

### 12. Get Template

**GET** `/templates/{id}`

Retrieves a specific template.

**Response** (200 OK):
```json
{
  "id": "template-uuid",
  "name": "Business Card Template",
  ...
}
```

**cURL Example**:
```bash
curl http://localhost:8080/templates/template-uuid
```

---

### 13. List Templates

**GET** `/templates?category=business&page=1&limit=10`

Lists all public templates.

**Query Parameters**:
- `category` (optional): Filter by category
- `page` (optional, default: 1)
- `limit` (optional, default: 10, max: 100)

**Response** (200 OK):
```json
{
  "data": [
    {
      "id": "template-uuid",
      "name": "Business Card Template",
      "category": "business",
      ...
    }
  ],
  "page": 1,
  "limit": 10,
  "total_count": 50,
  "total_pages": 5
}
```

**cURL Example**:
```bash
curl "http://localhost:8080/templates?category=business&page=1&limit=10"
```

---

## Database Schema

### designs
```sql
CREATE TABLE designs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL,
    name VARCHAR(255) NOT NULL,
    canvas_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    thumbnail_url VARCHAR(512),
    is_deleted BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);
```

### design_versions
```sql
CREATE TABLE design_versions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    design_id UUID NOT NULL REFERENCES designs(id) ON DELETE CASCADE,
    version_number INT NOT NULL,
    canvas_json JSONB NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(design_id, version_number)
);
```

### assets
```sql
CREATE TABLE assets (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL,
    type VARCHAR(50) NOT NULL CHECK (type IN ('image', 'font')),
    file_url VARCHAR(512) NOT NULL,
    file_size BIGINT NOT NULL,
    mime_type VARCHAR(100) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);
```

### templates
```sql
CREATE TABLE templates (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(255) NOT NULL,
    category VARCHAR(100),
    preview_url VARCHAR(512),
    canvas_json JSONB NOT NULL,
    is_public BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);
```

---

## Configuration

Environment variables (see `.env.example`):

| Variable | Description | Default |
|----------|-------------|---------|
| `SERVER_PORT` | HTTP server port | `8080` |
| `DB_HOST` | PostgreSQL host | `localhost` |
| `DB_PORT` | PostgreSQL port | `5432` |
| `DB_USER` | Database user | `postgres` |
| `DB_PASSWORD` | Database password | `postgres` |
| `DB_NAME` | Database name | `design_service` |
| `S3_ENDPOINT` | MinIO/S3 endpoint | `localhost:9000` |
| `S3_ACCESS_KEY_ID` | S3 access key | `minioadmin` |
| `S3_SECRET_ACCESS_KEY` | S3 secret key | `minioadmin` |
| `S3_BUCKET_NAME` | S3 bucket name | `design-assets` |
| `REDIS_ENABLED` | Enable Redis cache | `false` |

---

## Make Commands

```bash
make help              # Show all available commands
make build             # Build the binary
make run               # Run locally
make test              # Run tests
make docker-up         # Start all services
make docker-down       # Stop all services
make docker-logs       # View logs
make migrate           # Run database migrations
make dev               # Start development environment
```

---

## Production Considerations

1. **Authentication**: Replace `X-User-ID` header with JWT authentication
2. **Rate Limiting**: Add rate limiting middleware
3. **Monitoring**: Add Prometheus metrics and health checks
4. **Logging**: Use structured logging (e.g., zap, logrus)
5. **Error Handling**: Implement proper error codes and messages
6. **Validation**: Add comprehensive input validation
7. **Testing**: Add unit tests and integration tests
8. **CI/CD**: Set up automated testing and deployment
9. **Security**: Add HTTPS, CORS policies, input sanitization
10. **Scalability**: Use connection pooling, caching, horizontal scaling

---

## License

MIT

---

## Contributing

1. Fork the repository
2. Create a feature branch
3. Commit your changes
4. Push to the branch
5. Create a Pull Request

---

## Support

For issues and questions, please open an issue on GitHub.
