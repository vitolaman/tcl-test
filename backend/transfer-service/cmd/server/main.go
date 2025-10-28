package main

import (
	"log"
	"transfer-service/internal/config"
	"transfer-service/internal/database"
	"transfer-service/internal/handler"
	"transfer-service/internal/middleware"
	"transfer-service/internal/repository"
	"transfer-service/internal/service"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "transfer-service/docs" // Import generated docs
)

// @title Transfer Service API
// @version 1.0
// @description Pallet Transfer Service for Cold Storage WMS
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @BasePath /

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	if err := database.RunMigrations(db, "migrations"); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	transferRepo := repository.NewSQLTransferRepository(db)
	idempotencyRepo := repository.NewSQLIdempotencyRepository(db)
	outboxRepo := repository.NewSQLOutboxRepository(db)
	locationRepo := repository.NewMockLocationRepository()

	transferService := service.NewTransferService(transferRepo, idempotencyRepo, outboxRepo, locationRepo, cfg)

	transferHandler := handler.NewTransferHandler(transferService)

	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	router.Use(middleware.RequestLogger())
	router.Use(middleware.CORS())
	router.Use(middleware.RequestID())
	router.Use(middleware.MockAuth())
	router.Use(gin.Recovery())

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	router.GET("/health", transferHandler.HealthCheck)

	v1 := router.Group("/")
	{
		v1.GET("/transfers", transferHandler.ListTransferIDs)
		v1.POST("/transfers", transferHandler.CreateTransfer)
		v1.POST("/transfers/:id/accept", middleware.RequireRole("supervisor"), transferHandler.AcceptTransfer)
		v1.POST("/transfers/:id/complete", transferHandler.CompleteTransfer)
		v1.GET("/transfers/:id", transferHandler.GetTransfer)

		if cfg.IsDevelopment() {
			dev := v1.Group("/dev")
			{
				dev.POST("/flush-outbox", transferHandler.FlushOutbox)
			}
		}
	}

	log.Printf("Starting Transfer Service on port %s", cfg.Port)
	log.Printf("Environment: %s", cfg.Environment)
	log.Printf("Database: %s", cfg.DatabaseURL)

	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
