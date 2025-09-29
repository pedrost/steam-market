package entity

// CreateListingRequest request body for creating listings.
// @Description Request payload for creating a new listing.
type CreateListingRequest struct {
	ItemID         int     `json:"app_id" validate:"required,min=1"`
	MarketHashName string  `json:"market_hash_name" validate:"required,min=1"`
	Price          float64 `json:"price" validate:"required,min=0.01"`
	Currency       string  `json:"currency" validate:"required,len=3"`
} // @name CreateListingRequest

// UpdateListingRequest request body for updating listings.
// @Description Request payload for updating an existing listing.
type UpdateListingRequest struct {
	Price  *float64 `json:"price,omitempty" validate:"omitempty,min=0.01"`
	Status *string  `json:"status,omitempty" validate:"omitempty,oneof=active cancelled"`
} // @name UpdateListingRequest

// PaginatedResponse paginated response.
// @Description Paginated interface.
type PaginatedResponse struct {
	Data    interface{} `json:"data"`
	Total   int64       `json:"total"`
	Limit   int         `json:"limit"`
	Offset  int         `json:"offset"`
	HasMore bool        `json:"has_more"`
} // @name PaginatedResponse

// ListingsResponse paginated response for listings
// @Description Paginated list of listings
type ListingsResponse struct {
	Data       []Listing         `json:"data"`
	Pagination PaginatedResponse `json:"pagination"`
} // @name ListingsResponse

// ErrorResponse represents a standard API error response.
// @Description Standard error response format for all API endpoints.
type ErrorResponse struct {
	Error   string `json:"error" example:"Resource not found"`
	Message string `json:"message" example:"The requested listing could not be found"`
	Code    int    `json:"code" example:"404"`
} // @name ErrorResponse

// ValidationErrorResponse validation error response
// @Description Validation error response with field-specific errors
type ValidationErrorResponse struct {
	Error  string            `json:"error" example:"Validation failed"`
	Code   string            `json:"code" example:"VALIDATION_ERROR"`
	Fields map[string]string `json:"fields"`
} // @name ValidationErrorResponse

// HealthResponse represents the health check response.
type HealthResponse struct {
	Status    string            `json:"status" example:"ready"`
	Service   string            `json:"service" example:"listings-api"`
	Database  string            `json:"database,omitempty" example:"connected"`
	Timestamp string            `json:"timestamp"`
	Version   string            `json:"version" example:"1.0.0"`
	Details   map[string]string `json:"details,omitempty"`
} // @name HealthResponse
