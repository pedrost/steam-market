package router

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/swagger"
	_ "github.com/pedrost/steam-market/listings-api/docs" // swagger docs
	"github.com/pedrost/steam-market/listings-api/internal/handler"
)

type Handlers struct {
	Health  handler.HealthHandler
	Listing handler.ListingHandler
}

func Setup(app *fiber.App, handler Handlers) {
	app.Get("/swagger/*", swagger.HandlerDefault)

	api := app.Group("/api/v1")

	setupListingRoutes(api, &handler.Listing)
	setupHealthRoutes(api, &handler.Health)
}

func setupHealthRoutes(router fiber.Router, handler *handler.HealthHandler) {
	router.Get("/ping", handler.Ping)
	router.Get("/health", handler.Health)
	router.Get("/health/ready", handler.Ready)
}

func setupListingRoutes(router fiber.Router, handler *handler.ListingHandler) {
	listings := router.Group("/listings")

	listings.Get("/", handler.GetListings)
	listings.Get("/:id", handler.GetListing)
	listings.Post("/", handler.CreateListing)
	listings.Put("/:id", handler.UpdateListing)
	listings.Delete("/:id", handler.DeleteListing)

	listings.Get("/item/:ItemID/:marketHashName", handler.GetListingByItem)
	listings.Get("/search", handler.SearchListings)
	listings.Get("/trending", handler.GetTrendingListings)
}
