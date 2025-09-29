package handler

import (
	"log"
	"strconv"

	"github.com/pedrost/steam-market/listings-api/internal/entity"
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

func (h *ListingHandler) CreateListing(c *fiber.Ctx) error {
	var req entity.CreateListingRequest

	// Parse JSON body
	if err := c.BodyParser(&req); err != nil {
		log.Printf("Failed to parse request body: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "invalid request body",
			"message": err.Error(),
		})
	}

	// For now, we'll use a hardcoded user ID
	// In a real app, you'd get this from JWT token or session
	userID := c.Get("X-User-ID")
	if userID == "" {
		userID = "test-user-123" // TODO: Replace with real auth
	}

	// Create listing
	listing, err := h.listingService.CreateListing(c.Context(), &req, userID)
	if err != nil {
		if service.IsValidationError(err) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error":   "validation failed",
				"message": err.Error(),
			})
		}

		log.Printf("Failed to create listing: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "internal server error",
			"message": "failed to create listing",
		})
	}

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
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "missing listing ID",
			"message": "listing ID is required",
		})
	}

	listing, err := h.listingService.GetListing(c.Context(), id)
	if err != nil {
		if service.IsNotFound(err) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error":   "listing not found",
				"message": "listing with this ID does not exist",
			})
		}

		log.Printf("Failed to get listing: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "internal server error",
			"message": "failed to retrieve listing",
		})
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
	// Parse query parameters
	limit := 20 // default
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 100 {
			limit = parsed
		}
	}

	offset := 0 // default
	if o := c.Query("offset"); o != "" {
		if parsed, err := strconv.Atoi(o); err == nil && parsed >= 0 {
			offset = parsed
		}
	}

	// Get listings
	listings, total, err := h.listingService.GetListings(c.Context(), limit, offset)
	if err != nil {
		log.Printf("Failed to get listings: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "internal server error",
			"message": "failed to retrieve listings",
		})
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
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "missing listing ID",
			"message": "listing ID is required",
		})
	}

	var req entity.UpdateListingRequest
	if err := c.BodyParser(&req); err != nil {
		log.Printf("Failed to parse request body: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "invalid request body",
			"message": err.Error(),
		})
	}

	// Get user ID (in real app, from auth)
	userID := c.Get("X-User-ID")
	if userID == "" {
		userID = "test-user-123" // TODO: Replace with real auth
	}

	// Update listing
	listing, err := h.listingService.UpdateListing(c.Context(), id, &req, userID)
	if err != nil {
		if service.IsNotFound(err) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error":   "listing not found",
				"message": "listing with this ID does not exist",
			})
		}

		if service.IsUnauthorized(err) {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error":   "unauthorized",
				"message": "you can only update your own listings",
			})
		}

		if service.IsValidationError(err) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error":   "validation failed",
				"message": err.Error(),
			})
		}

		log.Printf("Failed to update listing: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "internal server error",
			"message": "failed to update listing",
		})
	}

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
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "missing listing ID",
			"message": "listing ID is required",
		})
	}

	// Get user ID (in real app, from auth)
	userID := c.Get("X-User-ID")
	if userID == "" {
		userID = "test-user-123" // TODO: Replace with real auth
	}

	// Delete listing
	err := h.listingService.DeleteListing(c.Context(), id, userID)
	if err != nil {
		if service.IsNotFound(err) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error":   "listing not found",
				"message": "listing with this ID does not exist",
			})
		}

		if service.IsUnauthorized(err) {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error":   "unauthorized",
				"message": "you can only delete your own listings",
			})
		}

		log.Printf("Failed to delete listing: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "internal server error",
			"message": "failed to delete listing",
		})
	}

	return c.Status(fiber.StatusNoContent).Send(nil)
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
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "missing parameters",
			"message": "both appId and marketHashName are required",
		})
	}

	appID, err := strconv.Atoi(appIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "invalid app ID",
			"message": "app ID must be a number",
		})
	}

	// Get listings for this item
	listings, err := h.listingService.GetListingsByItem(c.Context(), appID, marketHashName)
	if err != nil {
		log.Printf("Failed to get listings by item: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "internal server error",
			"message": "failed to retrieve listings",
		})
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
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "missing search query",
			"message": "query parameter 'q' is required",
		})
	}

	// Parse pagination
	limit := 20
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 100 {
			limit = parsed
		}
	}

	offset := 0
	if o := c.Query("offset"); o != "" {
		if parsed, err := strconv.Atoi(o); err == nil && parsed >= 0 {
			offset = parsed
		}
	}

	// Search listings
	listings, total, err := h.listingService.SearchListings(c.Context(), query, limit, offset)
	if err != nil {
		if service.IsValidationError(err) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error":   "invalid search query",
				"message": err.Error(),
			})
		}

		log.Printf("Failed to search listings: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "internal server error",
			"message": "failed to search listings",
		})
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
	// Parse limit
	limit := 10 // default for trending
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 50 {
			limit = parsed
		}
	}

	// Get trending listings
	listings, err := h.listingService.GetTrendingListings(c.Context(), limit)
	if err != nil {
		log.Printf("Failed to get trending listings: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "internal server error",
			"message": "failed to retrieve trending listings",
		})
	}

	return c.JSON(fiber.Map{
		"listings": listings,
		"count":    len(listings),
	})
}
