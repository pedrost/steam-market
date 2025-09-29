package router

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/swagger"
	_ "github.com/pedrost/steam-market/listings-api/docs" // swagger docs
	"github.com/pedrost/steam-market/listings-api/internal/handler"
)

func Setup(app *fiber.App, listingHandler *handler.ListingHandler, healthHandler *handler.HealthHandler) {
	app.Get("/ping", healthHandler.Ping)
	app.Get("/health", healthHandler.Health)
	app.Get("/health/ready", healthHandler.Ready)

	app.Get("/swagger/*", swagger.HandlerDefault)

	api := app.Group("/api/v1")

	setupListingRoutes(api, listingHandler)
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
