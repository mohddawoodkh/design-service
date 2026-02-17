# Design Service - Project Structure

## Overview

This document provides a complete overview of the design-service project structure and file organization.

## Directory Tree

```
design-service/
├── cmd/
│   └── main.go                          # Application entry point
│
├── internal/
│   ├── config/
│   │   └── config.go                    # Environment-based configuration
│   │
│   ├── handler/                         # HTTP Layer (Presentation)
│   │   ├── design_handler.go            # Design endpoints
│   │   ├── asset_handler.go             # Asset endpoints
│   │   ├── template_handler.go          # Template endpoints
│   │   └── utils.go                     # HTTP utilities
│   │
│   ├── service/                         # Business Logic Layer
│   │   ├── design_service.go            # Design business logic
│   │   ├── asset_service.go             # Asset business logic
│   │   └── template_service.go          # Template business logic
│   │
│   ├── repository/                      # Data Access Layer
│   │   ├── design_repository.go         # Design DB operations
│   │   ├── version_repository.go        # Version DB operations
│   │   ├── asset_repository.go          # Asset DB operations
│   │   └── template_repository.go       # Template DB operations
│   │
│   ├── models/
│   │   └── models.go                    # Domain models and DTOs
│   │
│   ├── middleware/                      # HTTP Middleware
│   │   ├── logger.go                    # Request logging
│   │   ├── cors.go                      # CORS headers
│   │   └── recovery.go                  # Panic recovery
│   │
│   ├── storage/
│   │   └── s3.go                        # S3/MinIO integration
│   │
│   └── validator/
│       └── validator.go                 # Input validation & compression
│
├── migrations/
│   └── 001_init.sql                     # Database schema
│
├── bin/                                 # Compiled binaries (gitignored)
│   └── design-service                   # Built executable (~12MB)
│
├── go.mod                               # Go module definition
├── go.sum                               # Go dependencies lock file
├── Dockerfile                           # Docker image configuration
├── docker-compose.yml                   # Multi-container orchestration
├── Makefile                             # Build automation
├── .env.example                         # Environment variables template
├── .gitignore                           # Git ignore rules
├── README.md                            # Main documentation
├── API_EXAMPLES.md                      # API usage examples
└── PROJECT_STRUCTURE.md                 # This file
```

## Clean Architecture Layers

```
┌─────────────────────────────────────────┐
│         Handler Layer (HTTP)            │
│  - Parse requests                       │
│  - Format responses                     │
│  - HTTP errors                          │
└──────────────┬──────────────────────────┘
               │
               ▼
┌─────────────────────────────────────────┐
│       Service Layer (Business)          │
│  - Business logic                       │
│  - Validation                           │
│  - Orchestration                        │
└──────────────┬──────────────────────────┘
               │
               ▼
┌─────────────────────────────────────────┐
│      Repository Layer (Data)            │
│  - SQL queries                          │
│  - Database operations                  │
│  - Data mapping                         │
└─────────────────────────────────────────┘
```

## Key Statistics

- **Total Go Files**: 19
- **Total Lines of Code**: ~2,100
- **Database Tables**: 4
- **API Endpoints**: 13
- **Dependencies**: 5 (production)
- **Compiled Binary Size**: 12MB

## Build & Run

```bash
# Quick start with Docker
make docker-up && make migrate

# Local development
make run

# Build binary
make build
```

## License

MIT
