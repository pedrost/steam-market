// steam-market/listings-api/cmd/api/main.go
package main

import (
	"log"

	"github.com/pedrost/steam-market/listings-api/internal/config"
	"github.com/pedrost/steam-market/listings-api/internal/database"
	"github.com/pedrost/steam-market/listings-api/internal/handler"
	"github.com/pedrost/steam-market/listings-api/internal/repository"
	"github.com/pedrost/steam-market/listings-api/internal/router"
	"github.com/pedrost/steam-market/listings-api/internal/service"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

// Dependencies holds all application dependencies
type Dependencies struct {
	Config            *config.Config
	DB                database.Database
	ListingRepository repository.ListingRepository
	ListingService    service.ListingService
	ListingHandler    *handler.ListingHandler
	HealthHandler     *handler.HealthHandler
}

func main() {
	cfg := config.Load()

	deps, err := initDependencies(cfg)
	if err != nil {
		log.Fatal("Failed to initialize dependencies:", err)
	}

	defer deps.DB.Close()

	app := fiber.New(fiber.Config{
		AppName: "Steam Market Listings API",
	})

	setupMiddleware(app)

	router.Setup(app, deps.ListingHandler, deps.HealthHandler)

	port := cfg.Server.Port

	log.Printf("🚀 Server starting on port %s", port)
	log.Fatal(app.Listen(":" + port))
}

func initDependencies(cfg *config.Config) (*Dependencies, error) {
	db, err := database.NewConnection(&cfg.Database)
	if err != nil {
		return nil, err
	}

	listingRepo := repository.NewListingRepository(db)

	listingService := service.NewListingService(listingRepo)

	listingHandler := handler.NewListingHandler(listingService)
	healthHandler := handler.NewHealthHandler(db)

	return &Dependencies{
		Config:            cfg,
		DB:                db,
		ListingRepository: listingRepo,
		ListingService:    listingService,
		ListingHandler:    listingHandler,
		HealthHandler:     healthHandler,
	}, nil
}

func setupMiddleware(app *fiber.App) {
	app.Use(recover.New())
	app.Use(logger.New(logger.Config{
		Format: "[${time}] ${status} - ${method} ${path} - ${latency}\n",
	}))
	app.Use(cors.New())
}
