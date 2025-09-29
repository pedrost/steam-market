package handler

import (
	"log/slog"
	"strconv"

	"github.com/pedrost/steam-market/listings-api/internal/entity"
	"github.com/pedrost/steam-market/listings-api/internal/helper"
	"github.com/pedrost/steam-market/listings-api/internal/service"

	"github.com/gofiber/fiber/v2"
)

type ListingHandler struct {
	listingService service.ListingService
}

func NewListingHandler(listingService service.ListingService) *ListingHandler {
	return &ListingHandler{
		listingService: listingService,
	}
}

// CreateListing godoc
// @Summary Create new listing
// @Description Create a new Steam marketplace listing for an item
// @Tags listings
// @Accept json
// @Produce json
// @Param listing body entity.CreateListingRequest true "Listing data"
// @Success 201 {object} entity.Listing "Listing created successfully"
// @Failure 400 {object} ErrorResponse "Invalid request data or validation failed"
// @Failure 401 {object} ErrorResponse "Authentication required"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /api/v1/listings [post]
func (h *ListingHandler) CreateListing(c *fiber.Ctx) error {
	var req entity.CreateListingRequest

	// Parse JSON body
	if err := c.BodyParser(&req); err != nil {
		slog.ErrorContext(c.Context(), "failed to parse request body", "error", err)
		return h.respondError(c, fiber.StatusBadRequest, "invalid_request_body", "request body is malformed")
	}

	// Get user ID from auth middleware
	userID, ok := c.Locals("userID").(string)
	if !ok || userID == "" {
		return h.respondError(c, fiber.StatusUnauthorized, "unauthorized", "authentication required")
	}

	ctx := c.Context()

	// Create listing
	listing, err := h.listingService.CreateListing(ctx, &req, userID)
	if err != nil {
		if service.IsValidationError(err) {
			return h.respondError(c, fiber.StatusBadRequest, "validation_failed", err.Error())
		}

		slog.ErrorContext(ctx, "failed to create listing",
			"error", err,
			"user_id", userID,
		)
		return h.respondError(c, fiber.StatusInternalServerError, "server_error", "failed to create listing")
	}

	slog.InfoContext(ctx, "listing created successfully",
		"listing_id", listing.ID,
		"user_id", userID,
	)

	return c.Status(fiber.StatusCreated).JSON(listing)
}

// GetListing retrieves a specific listing by ID.
// @Summary Get listing by ID
// @Description Retrieve a specific Steam marketplace listing by its unique identifier
// @Tags listings
// @Accept json
// @Produce json
// @Param id path string true "Listing ID" format(uuid)
// @Success 200 {object} entity.Listing
// @Failure 400 {object} ErrorResponse "Invalid listing ID format"
// @Failure 404 {object} ErrorResponse "Listing not found"
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/listings/{id} [get]
func (h *ListingHandler) GetListing(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return h.respondError(c, fiber.StatusBadRequest, "invalid_request", "listing ID is required")
	}

	ctx := c.Context()

	listing, err := h.listingService.GetListing(ctx, id)
	if err != nil {
		if service.IsNotFound(err) {
			return h.respondError(c, fiber.StatusNotFound, "listing_not_found", "listing does not exist")
		}

		slog.ErrorContext(ctx, "failed to get listing",
			"error", err,
			"listing_id", id,
		)
		return h.respondError(c, fiber.StatusInternalServerError, "server_error", "failed to retrieve listing")
	}

	return c.JSON(listing)
}

// GetListings retrieves all listings with pagination and filtering.
// @Summary Get all listings
// @Description Retrieve a paginated list of all Steam marketplace listings with optional filtering
// @Tags listings
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1) minimum(1)
// @Param limit query int false "Items per page" default(10) minimum(1) maximum(100)
// @Param sort query string false "Sort field" Enums(price, created_at, updated_at) default(created_at)
// @Param sort_dir query string false "Sort direction" Enums(asc, desc) default(desc)
// @Param status query string false "Filter by status" Enums(active, sold, cancelled)
// @Param app_id query int false "Filter by Steam App ID"
// @Param currency query string false "Filter by currency" Enums(USD, EUR, GBP)
// @Success 200 {object} ListingsResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/listings [get]
func (h *ListingHandler) GetListings(c *fiber.Ctx) error {
	// Fixed: was using "offset" for both parameters
	limit := helper.ParseBoundedInt(c.Query("limit"), 20, 100)
	offset := helper.ParsePositiveInt(c.Query("offset"), 0)

	ctx := c.Context()

	// Get listings
	listings, total, err := h.listingService.GetListings(ctx, limit, offset)
	if err != nil {
		slog.ErrorContext(ctx, "failed to get listings",
			"error", err,
			"limit", limit,
			"offset", offset,
		)
		return h.respondError(c, fiber.StatusInternalServerError, "server_error", "failed to retrieve listings")
	}

	// Return paginated response
	return c.JSON(entity.PaginatedResponse{
		Data:    listings,
		Total:   total,
		Limit:   limit,
		Offset:  offset,
		HasMore: int64(offset+limit) < total,
	})
}

// UpdateListing godoc
// @Summary Update listing
// @Description Update an existing Steam marketplace listing (partial updates supported)
// @Tags listings
// @Accept json
// @Produce json
// @Param id path string true "Listing ID" format(uuid)
// @Param listing body UpdateListingRequest true "Updated listing data"
// @Success 200 {object} entity.Listing
// @Failure 400 {object} ErrorResponse "Invalid request data"
// @Failure 404 {object} ErrorResponse "Listing not found"
// @Failure 422 {object} ValidationErrorResponse "Validation failed"
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/listings/{id} [put]
func (h *ListingHandler) UpdateListing(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return h.respondError(c, fiber.StatusBadRequest, "invalid_request", "listing ID is required")
	}

	var req entity.UpdateListingRequest
	if err := c.BodyParser(&req); err != nil {
		slog.ErrorContext(c.Context(), "failed to parse request body", "error", err)
		return h.respondError(c, fiber.StatusBadRequest, "invalid_request_body", "request body is malformed")
	}

	// Get user ID (in real app, from auth)
	userID := c.Get("X-User-ID")
	if userID == "" {
		userID = "test-user-123" // TODO: Replace with real auth
	}

	ctx := c.Context()

	// Update listing
	listing, err := h.listingService.UpdateListing(ctx, id, &req, userID)
	if err != nil {
		switch {
		case service.IsNotFound(err):
			return h.respondError(c, fiber.StatusNotFound, "listing_not_found", "listing does not exist")
		case service.IsUnauthorized(err):
			return h.respondError(c, fiber.StatusForbidden, "access_denied", "you can only update your own listings")
		case service.IsValidationError(err):
			return h.respondError(c, fiber.StatusBadRequest, "validation_failed", err.Error())
		default:
			slog.ErrorContext(ctx, "failed to update listing",
				"error", err,
				"listing_id", id,
				"user_id", userID,
			)
			return h.respondError(c, fiber.StatusInternalServerError, "server_error", "failed to update listing")
		}
	}

	slog.InfoContext(ctx, "listing updated successfully",
		"listing_id", id,
		"user_id", userID,
	)

	return c.JSON(listing)
}

// DeleteListing godoc
// @Summary Delete listing
// @Description Delete a Steam marketplace listing (soft delete - marks as cancelled)
// @Tags listings
// @Accept json
// @Produce json
// @Param id path string true "Listing ID" format(uuid)
// @Success 204 "Listing deleted successfully"
// @Failure 400 {object} ErrorResponse "Invalid listing ID format"
// @Failure 404 {object} ErrorResponse "Listing not found"
// @Failure 409 {object} ErrorResponse "Cannot delete sold listing"
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/listings/{id} [delete]
func (h *ListingHandler) DeleteListing(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return h.respondError(c, fiber.StatusBadRequest, "invalid_request", "listing ID is required")
	}

	// Get user ID (in real app, from auth)
	userID := c.Get("X-User-ID")
	if userID == "" {
		userID = "test-user-123" // TODO: Replace with real auth
	}

	ctx := c.Context()

	if err := h.listingService.DeleteListing(ctx, id, userID); err != nil {
		switch {
		case service.IsNotFound(err):
			return h.respondError(c, fiber.StatusNotFound, "listing_not_found", "listing does not exist")
		case service.IsUnauthorized(err):
			return h.respondError(c, fiber.StatusForbidden, "access_denied", "you can only delete your own listings")
		default:
			slog.ErrorContext(ctx, "failed to delete listing",
				"error", err,
				"listing_id", id,
				"user_id", userID,
			)
			return h.respondError(c, fiber.StatusInternalServerError, "server_error", "failed to delete listing")
		}
	}

	slog.InfoContext(ctx, "listing deleted successfully",
		"listing_id", id,
		"user_id", userID,
	)

	return c.SendStatus(fiber.StatusNoContent)
}

// GetListingByItem godoc
// @Summary Get listings by Steam item
// @Description Retrieve all listings for a specific Steam item by App ID and market hash name
// @Tags listings
// @Accept json
// @Produce json
// @Param ItemID path int true "Steam App ID" example(730)
// @Param marketHashName path string true "Steam Market Hash Name" example("AK-47 | Redline (Field-Tested)")
// @Param page query int false "Page number" default(1) minimum(1)
// @Param limit query int false "Items per page" default(10) minimum(1) maximum(100)
// @Param status query string false "Filter by status" Enums(active, sold, cancelled)
// @Success 200 {object} ListingsResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/listings/item/{ItemID}/{marketHashName} [get]
func (h *ListingHandler) GetListingByItem(c *fiber.Ctx) error {
	// Parse path parameters
	appIDStr := c.Params("appId")
	marketHashName := c.Params("marketHashName")

	if appIDStr == "" || marketHashName == "" {
		return h.respondError(
			c,
			fiber.StatusBadRequest,
			"invalid_request",
			"both appId and marketHashName are required",
		)
	}

	appID, err := strconv.Atoi(appIDStr)
	if err != nil {
		return h.respondError(c, fiber.StatusBadRequest, "invalid_app_id", "app ID must be a number")
	}

	ctx := c.Context()

	// Get listings for this item
	listings, err := h.listingService.GetListingsByItem(ctx, appID, marketHashName)
	if err != nil {
		slog.ErrorContext(ctx, "failed to get listings by item",
			"error", err,
			"app_id", appID,
			"market_hash_name", marketHashName,
		)
		return h.respondError(c, fiber.StatusInternalServerError, "server_error", "failed to retrieve listings")
	}

	return c.JSON(fiber.Map{
		"app_id":           appID,
		"market_hash_name": marketHashName,
		"listings":         listings,
		"count":            len(listings),
	})
}

// SearchListings godoc
// @Summary Search listings
// @Description Search Steam marketplace listings with advanced filtering options
// @Tags listings
// @Accept json
// @Produce json
// @Param q query string false "Search query (searches in market hash name)"
// @Param app_id query int false "Filter by Steam App ID"
// @Param min_price query number false "Minimum price filter"
// @Param max_price query number false "Maximum price filter"
// @Param currency query string false "Filter by currency" Enums(USD, EUR, GBP)
// @Param status query string false "Filter by status" Enums(active, sold, cancelled) default(active)
// @Param page query int false "Page number" default(1) minimum(1)
// @Param limit query int false "Items per page" default(10) minimum(1) maximum(100)
// @Param sort query string false "Sort field" Enums(price, created_at, updated_at) default(created_at)
// @Param sort_dir query string false "Sort direction" Enums(asc, desc) default(desc)
// @Success 200 {object} ListingsResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/listings/search [get]
func (h *ListingHandler) SearchListings(c *fiber.Ctx) error {
	query := c.Query("q")
	if query == "" {
		return h.respondError(c, fiber.StatusBadRequest, "invalid_request", "query parameter 'q' is required")
	}

	// Parse pagination using helper
	limit := helper.ParseBoundedInt(c.Query("limit"), 20, 100)
	offset := helper.ParsePositiveInt(c.Query("offset"), 0)

	ctx := c.Context()

	// Search listings
	listings, total, err := h.listingService.SearchListings(ctx, query, limit, offset)
	if err != nil {
		if service.IsValidationError(err) {
			return h.respondError(c, fiber.StatusBadRequest, "validation_failed", err.Error())
		}

		slog.ErrorContext(ctx, "failed to search listings",
			"error", err,
			"query", query,
			"limit", limit,
			"offset", offset,
		)
		return h.respondError(c, fiber.StatusInternalServerError, "server_error", "failed to search listings")
	}

	return c.JSON(entity.PaginatedResponse{
		Data:    listings,
		Total:   total,
		Limit:   limit,
		Offset:  offset,
		HasMore: int64(offset+limit) < total,
	})
}

// GetTrendingListings godoc
// @Summary Get trending listings
// @Description Retrieve currently trending Steam marketplace listings based on recent activity
// @Tags listings
// @Accept json
// @Produce json
// @Param limit query int false "Number of trending listings" default(10) minimum(1) maximum(50)
// @Param timeframe query string false "Trending timeframe" Enums(1h, 6h, 24h, 7d) default(24h)
// @Success 200 {object} ListingsResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/listings/trending [get]
func (h *ListingHandler) GetTrendingListings(c *fiber.Ctx) error {
	// Parse limit using helper
	limit := helper.ParseBoundedInt(c.Query("limit"), 10, 50)

	ctx := c.Context()

	// Get trending listings
	listings, err := h.listingService.GetTrendingListings(ctx, limit)
	if err != nil {
		slog.ErrorContext(ctx, "failed to get trending listings",
			"error", err,
			"limit", limit,
		)
		return h.respondError(
			c,
			fiber.StatusInternalServerError,
			"server_error",
			"failed to retrieve trending listings",
		)
	}

	return c.JSON(fiber.Map{
		"listings": listings,
		"count":    len(listings),
	})
}

// Helper method to standardize error responses
func (h *ListingHandler) respondError(c *fiber.Ctx, status int, code, message string) error {
	return c.Status(status).JSON(fiber.Map{
		"error": fiber.Map{
			"code":    code,
			"message": message,
		},
	})
}
