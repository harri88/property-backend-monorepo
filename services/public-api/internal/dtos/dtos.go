package dtos

import "encoding/json"

// Listing represents a listing returned by the listing service.
// swagger:model Listing
type Listing struct {
	ID          int64  `json:"id" example:"123"`
	UserID      int64  `json:"user_id" example:"42"`
	ListingType string `json:"listing_type" example:"rent"`
	Price       int    `json:"price" example:"1000"`
	CreatedAt   int64  `json:"created_at" example:"1609459200"`
	UpdatedAt   int64  `json:"updated_at" example:"1609459200"`
	User        *User  `json:"user,omitempty"` // Aggregated field
}

// User represents a user returned by the user service.
// swagger:model User
type User struct {
	ID        int64  `json:"id" example:"42"`
	Name      string `json:"name" example:"Jane Doe"`
	CreatedAt int64  `json:"created_at" example:"1609459200"`
	UpdatedAt int64  `json:"updated_at" example:"1609459200"`
}

// ListingServiceResponse wraps listing service responses.
// swagger:model ListingServiceResponse
type ListingServiceResponse struct {
	Result   bool      `json:"result" example:"true"`
	Listings []Listing `json:"listings"`
}

// UserServiceResponse wraps user service responses.
// swagger:model UserServiceResponse
type UserServiceResponse struct {
	Result bool `json:"result" example:"true"`
	User   User `json:"user"`
}

// UpstreamCreateResponse represents a generic create response from upstream services.
// swagger:model UpstreamCreateResponse
type UpstreamCreateResponse struct {
	Result  bool            `json:"result" example:"true"`
	Listing json.RawMessage `json:"listing"`
	User    json.RawMessage `json:"user"`
}

// GetListings request/response and create DTOs
// swagger:model GetListingsRequest
type GetListingsRequest struct {
	PageNum  int    `json:"page_num" example:"1"`
	PageSize int    `json:"page_size" example:"10"`
	UserID   string `json:"user_id,omitempty" example:"42"`
}

// swagger:model GetListingsResponse
type GetListingsResponse = ListingServiceResponse

// swagger:model CreateUserRequest
type CreateUserRequest struct {
	Name string `json:"name" example:"Harri"`
}

// swagger:model CreateUserResponse
type CreateUserResponse struct {
	User User `json:"user"`
}

// swagger:model CreateListingRequest
type CreateListingRequest struct {
	UserID      int64  `json:"user_id" example:"1"`
	ListingType string `json:"listing_type" example:"rent"`
	Price       int    `json:"price" example:"6000"`
}

// swagger:model CreateListingResponse
type CreateListingResponse struct {
	Listing Listing `json:"listing"`
}
