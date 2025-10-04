package handler

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/pedrost/steam-market/listings-api/internal/http"
)

type HealthHandler struct {
	db DB
}

type DB interface {
	Ping(ctx context.Context) error
}

func NewHealthHandler(db DB) *HealthHandler {
	return &HealthHandler{
		db: db,
	}
}

// HealthResponse represents the health check response.
type HealthResponse struct {
	Status    string            `json:"status" example:"ok"`
	Service   string            `json:"service" example:"listings-api"`
	Timestamp string            `json:"timestamp"`
	Version   string            `json:"version" example:"1.0.0"`
	Details   map[string]string `json:"details,omitempty"`
} // @name HealthResponse

// Ping handles basic connectivity checks.
// @Summary Ping endpoint
// @Description Simple ping endpoint for basic connectivity check
// @Tags health
// @Accept json
// @Produce json
// @Success 200 {object} map[string]string
// @Router /ping [get]
func (h *HealthHandler) Ping(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"message": "pong",
	})
}

// Health performs detailed health checks.
// @Summary Health check
// @Description Detailed health check including dependencies
// @Tags health
// @Accept json
// @Produce json
// @Success 200 {object} HealthResponse
// @Failure 503 {object} errordto.ErrorResponse
// @Router /health [get]
func (h *HealthHandler) Health(c *fiber.Ctx) error {
	details := make(map[string]string)
	status := "ok"

	// Check database connection
	if err := h.db.Ping(c.Context()); err != nil {
		details["database"] = "unhealthy: " + err.Error()
		status = "degraded"
	} else {
		details["database"] = "healthy"
	}

	httpStatus := fiber.StatusOK
	if status == "degraded" {
		httpStatus = fiber.StatusServiceUnavailable
	}

	return c.Status(httpStatus).JSON(HealthResponse{
		Status:    status,
		Service:   "listings-api",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Version:   "1.0.0",
		Details:   details,
	})
}

// Ready checks if the service is ready to handle requests.
// @Summary Readiness check
// @Description Check if service is ready to handle requests
// @Tags health
// @Accept json
// @Produce json
// @Success 200 {object} HealthResponse
// @Failure 503 {object} errordto.ErrorResponse
// @Router /health/ready [get]
func (h *HealthHandler) Ready(c *fiber.Ctx) error {
	if err := h.db.Ping(c.Context()); err != nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(http.ErrorResponse{
			Error:   "Service not ready",
			Message: "Database connection failed",
			Code:    fiber.StatusServiceUnavailable,
		})
	}

	return c.JSON(HealthResponse{
		Status:    "ready",
		Service:   "listings-api",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Version:   "1.0.0",
		Details: map[string]string{
			"database": "connected",
		},
	})
}
