package main

import (
	"fmt"
	"log"
	"med-doc-backend/internal/adapters/handlers"
	"med-doc-backend/internal/adapters/middleware"
	"med-doc-backend/internal/adapters/repository"
	"med-doc-backend/internal/adapters/storage"
	"med-doc-backend/internal/core/domain"
	"med-doc-backend/internal/core/services"
	"os"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// 1. Setup Database
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		getEnv("DB_HOST", "localhost"),
		getEnv("DB_USER", "postgres"),
		getEnv("DB_PASSWORD", "root"),
		getEnv("DB_NAME", "health-tech"),
		getEnv("DB_PORT", "5432"),
	)

	fmt.Printf("Connecting to DB: host=%s dbname=%s\n", getEnv("DB_HOST", "localhost"), getEnv("DB_NAME", "health-tech"))

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Auto-migrate the schema
	if err := db.AutoMigrate(&domain.Document{}); err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	// 2. Setup Adapters
	repo := repository.NewPostgresRepository(db)
	store := storage.NewLocalFileStorage("./uploads") // Local storage path

	// 3. Setup Service
	svc := services.NewDocumentService(repo, store)

	// 4. Setup Handlers
	handler := handlers.NewDocumentHandler(svc)

	// 5. Setup Router
	r := gin.Default()

	// Public Health Check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Protected Routes
	api := r.Group("/documents")
	api.Use(middleware.AuthMiddleware())
	{
		api.POST("/upload", handler.Upload)
		api.GET("", handler.List)
		api.GET("/:id/download", handler.Download)
		api.DELETE("/:id", handler.Delete)
	}

	// 6. Run
	port := getEnv("PORT", "8080")
	log.Printf("Server running on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to run server:", err)
	}
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
