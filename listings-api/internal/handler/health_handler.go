package handler

import (
	"time"

	"github.com/pedrost/steam-market/listings-api/internal/database"
	"github.com/pedrost/steam-market/listings-api/internal/entity"

	"github.com/gofiber/fiber/v2"
)

type HealthHandler struct {
	db database.Database
}

func NewHealthHandler(db database.Database) *HealthHandler {
	return &HealthHandler{
		db: db,
	}
}

// Ping godoc
// @Summary Ping endpoint
// @Description Simple ping endpoint for basic connectivity check
// @Tags health
// @Accept json
// @Produce json
// @Success 200 {object} map[string]string
// @Router /ping [get]
func (h *HealthHandler) Ping(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"message":   "pong",
		"service":   "listings-api",
		"status":    "healthy",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}

// Health godoc
// @Summary Health check
// @Description Detailed health check including dependencies
// @Tags health
// @Accept json
// @Produce json
// @Success 200 {object} HealthResponse
// @Failure 503 {object} ErrorResponse
// @Router /health [get]
func (h *HealthHandler) Health(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status":    "healthy",
		"service":   "listings-api",
		"version":   "1.0.0",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}

// Ready godoc
// @Summary Readiness check
// @Description Check if service is ready to handle requests
// @Tags health
// @Accept json
// @Produce json
// @Success 200 {object} HealthResponse
// @Failure 503 {object} ErrorResponse
// @Router /health/ready [get]
func (h *HealthHandler) Ready(c *fiber.Ctx) error {
	if err := h.db.Ping(); err != nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
			"status":    "not ready",
			"service":   "listings-api",
			"error":     "database connection failed",
			"timestamp": time.Now().UTC().Format(time.RFC3339),
		})
	}

	return c.JSON(entity.HealthResponse{
		Status:    "ready",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Version:   "1.0.0",
	})
}
