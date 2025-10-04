package http

// PaginatedResponse paginated response.
// @Description Paginated interface.
type PaginatedResponse struct {
	Data    interface{} `json:"data"`
	Total   int64       `json:"total"`
	Limit   int         `json:"limit"`
	Offset  int         `json:"offset"`
	HasMore bool        `json:"has_more"`
} // @name PaginatedResponse

// ErrorResponse represents a standard API error response.
// @Description Standard error response format for all API endpoints.
type ErrorResponse struct {
	Error   string `json:"error" example:"Resource not found"`
	Message string `json:"message" example:"The requested object could not be found"`
	Code    int    `json:"code" example:"404"`
} // @name ErrorResponse

// ValidationErrorResponse validation error response
// @Description Validation error response with field-specific errors
type ValidationErrorResponse struct {
	Error  string            `json:"error" example:"Validation failed"`
	Code   string            `json:"code" example:"VALIDATION_ERROR"`
	Fields map[string]string `json:"fields"`
} // @name ValidationErrorResponse
