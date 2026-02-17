package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"design-service/internal/config"
	"design-service/internal/handler"
	"design-service/internal/middleware"
	"design-service/internal/repository"
	"design-service/internal/service"
	"design-service/internal/storage"
	"design-service/internal/validator"

	_ "github.com/lib/pq"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize database
	db, err := initDB(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Initialize S3 storage
	s3Storage, err := storage.NewS3Storage(&cfg.S3)
	if err != nil {
		log.Fatalf("Failed to initialize S3 storage: %v", err)
	}

	// Initialize repositories
	designRepo := repository.NewDesignRepository(db)
	versionRepo := repository.NewVersionRepository(db)
	assetRepo := repository.NewAssetRepository(db)
	templateRepo := repository.NewTemplateRepository(db)

	// Initialize validator
	val := validator.NewValidator()

	// Initialize services
	designService := service.NewDesignService(designRepo, versionRepo, val)
	assetService := service.NewAssetService(assetRepo, s3Storage, val)
	templateService := service.NewTemplateService(templateRepo, designRepo, val)

	// Initialize handlers
	designHandler := handler.NewDesignHandler(designService)
	assetHandler := handler.NewAssetHandler(assetService)
	templateHandler := handler.NewTemplateHandler(templateService)

	// Setup router
	mux := setupRouter(designHandler, assetHandler, templateHandler)

	// Apply middleware
	handler := middleware.Recovery(middleware.Logger(middleware.CORS(mux)))

	// Create server
	server := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      handler,
		ReadTimeout:  time.Duration(cfg.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.Server.WriteTimeout) * time.Second,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Server starting on port %s", cfg.Server.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Wait for interrupt signal for graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Server shutting down...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(cfg.Server.ShutdownTimeout)*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}

// initDB initializes the database connection
func initDB(cfg *config.Config) (*sql.DB, error) {
	db, err := sql.Open("postgres", cfg.Database.GetDSN())
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Test connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// Set connection pool settings
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	log.Println("Database connection established")
	return db, nil
}

// setupRouter sets up all routes
func setupRouter(
	designHandler *handler.DesignHandler,
	assetHandler *handler.AssetHandler,
	templateHandler *handler.TemplateHandler,
) *http.ServeMux {
	mux := http.NewServeMux()

	// Health check
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"healthy"}`))
	})

	// Design routes
	mux.HandleFunc("/designs", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			designHandler.CreateDesign(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/designs/", func(w http.ResponseWriter, r *http.Request) {
		// Handle different design endpoints
		if r.URL.Path == "/designs/" || r.URL.Path == "/designs" {
			http.Error(w, "Not found", http.StatusNotFound)
			return
		}

		// Check for /designs/{id}/duplicate
		if len(r.URL.Path) > len("/designs/") && r.Method == http.MethodPost {
			if r.URL.Path[len(r.URL.Path)-10:] == "/duplicate" {
				designHandler.DuplicateDesign(w, r)
				return
			}
		}

		// Check for /designs/{id}/versions
		if len(r.URL.Path) > len("/designs/") && r.Method == http.MethodGet {
			if r.URL.Path[len(r.URL.Path)-9:] == "/versions" {
				designHandler.GetVersionHistory(w, r)
				return
			}
		}

		// Check for /designs/{id}/autosave
		if len(r.URL.Path) > len("/designs/") && r.Method == http.MethodPatch {
			if r.URL.Path[len(r.URL.Path)-9:] == "/autosave" {
				designHandler.AutoSave(w, r)
				return
			}
		}

		// Handle /designs/{id}
		switch r.Method {
		case http.MethodGet:
			designHandler.GetDesign(w, r)
		case http.MethodPut:
			designHandler.UpdateDesign(w, r)
		case http.MethodDelete:
			designHandler.DeleteDesign(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Asset routes
	mux.HandleFunc("/assets/upload", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			assetHandler.UploadAsset(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/assets", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			assetHandler.ListAssets(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/assets/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/assets/" || r.URL.Path == "/assets" {
			if r.Method == http.MethodGet {
				assetHandler.ListAssets(w, r)
			} else {
				http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			}
			return
		}

		if r.Method == http.MethodGet {
			assetHandler.GetAsset(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Template routes
	mux.HandleFunc("/templates", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			templateHandler.ListTemplates(w, r)
		case http.MethodPost:
			templateHandler.CreateTemplate(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/templates/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/templates/" || r.URL.Path == "/templates" {
			if r.Method == http.MethodGet {
				templateHandler.ListTemplates(w, r)
			} else {
				http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			}
			return
		}

		if r.Method == http.MethodGet {
			templateHandler.GetTemplate(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	return mux
}
