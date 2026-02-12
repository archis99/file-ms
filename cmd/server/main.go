package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	appconfig "github.com/archis99/file-ms/internal/config"
	"github.com/archis99/file-ms/internal/handler"
	"github.com/archis99/file-ms/internal/repository"
	"github.com/archis99/file-ms/internal/service"
	"github.com/archis99/file-ms/internal/storage"
	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

func main() {
	if err := godotenv.Load(); err == nil {
		log.Println("Loaded .env file")
	} else {
		log.Println("No .env file found, relying on environment variables")
	}
	
	ctx := context.Background()
	cfg := appconfig.Load()

	// Connect to Postgres
	db, err := sqlx.Connect("postgres", cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer db.Close()

	log.Println("Connected to Postgres")

	// Load AWS config
	awsCfg, err := config.LoadDefaultConfig(
		ctx,
		config.WithRegion(cfg.AWSRegion),
	)
	if err != nil {
		log.Fatalf("unable to load AWS config: %v", err)
	}

	var s3Client *s3.Client

	if cfg.S3Endpoint != "" {
		// Local MinIO
		s3Client = s3.NewFromConfig(awsCfg, func(o *s3.Options) {
			o.BaseEndpoint = &cfg.S3Endpoint
			o.UsePathStyle = true
		})
	} else {
		// Real AWS
		s3Client = s3.NewFromConfig(awsCfg)
	}

	log.Println("S3 client initialized")

	// Initialize infrastructure
	fileRepo := repository.NewPostgresFileRepository(db)
	objectStorage := storage.NewS3Storage(s3Client, cfg.S3Bucket)

	// Initialize service
	fileService := service.NewFileService(fileRepo, objectStorage)

	// Router
	r := chi.NewRouter()

	fileHandler := handler.NewFileHandler(fileService)

	r.Route("/files", func(r chi.Router) {
		r.Post("/", fileHandler.Upload)
		r.Get("/{id}", fileHandler.Get)
		r.Delete("/{id}", fileHandler.Delete)
	})

	server := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: r,
	}

	// 7️⃣ Start server (with graceful shutdown)
	go func() {
		log.Printf("Server running on port %s", cfg.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen error: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	ctxShutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctxShutdown); err != nil {
		log.Fatalf("server forced to shutdown: %v", err)
	}

	log.Println("Server exiting")
}
