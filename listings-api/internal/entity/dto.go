package entity

type CreateListingRequest struct {
	ItemID         int     `json:"app_id" validate:"required,min=1"`
	MarketHashName string  `json:"market_hash_name" validate:"required,min=1"`
	Price          float64 `json:"price" validate:"required,min=0.01"`
	Currency       string  `json:"currency" validate:"required,len=3"`
}

type UpdateListingRequest struct {
	Price  *float64 `json:"price,omitempty" validate:"omitempty,min=0.01"`
	Status *string  `json:"status,omitempty" validate:"omitempty,oneof=active cancelled"`
}

type PaginatedResponse struct {
	Data    interface{} `json:"data"`
	Total   int64       `json:"total"`
	Limit   int         `json:"limit"`
	Offset  int         `json:"offset"`
	HasMore bool        `json:"has_more"`
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
	Code    int    `json:"code"`
}
