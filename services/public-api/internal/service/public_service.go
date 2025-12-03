package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/harri88/property-backend-monorepo/services/public-api/internal/adapter"
	"github.com/harri88/property-backend-monorepo/services/public-api/internal/dtos"
)

// PublicService encapsulates calls to downstream services and aggregation logic.
type PublicService struct {
	listingServiceURL string
	userServiceURL    string

	listingClient adapter.HTTPClient
	userClient    adapter.HTTPClient
}

// NewPublicService constructs a new PublicService.
func NewPublicService(listingServiceURL, userServiceURL string, listingClient, userClient adapter.HTTPClient) *PublicService {
	return &PublicService{
		listingServiceURL: listingServiceURL,
		userServiceURL:    userServiceURL,
		listingClient:     listingClient,
		userClient:        userClient,
	}
}

// GetAggregatedListings retrieves listings from the listing service and enriches them with user data.
func (s *PublicService) GetAggregatedListings(ctx context.Context, req dtos.GetListingsRequest) (dtos.ListingServiceResponse, error) {
	var result dtos.ListingServiceResponse

	// Build upstream query string from DTO (assumes caller set defaults)
	params := fmt.Sprintf("page_num=%d&page_size=%d", req.PageNum, req.PageSize)
	if req.UserID != "" {
		params = fmt.Sprintf("%s&user_id=%s", params, req.UserID)
	}

	listingURL := fmt.Sprintf("%s/listings?%s", s.listingServiceURL, params)
	respBytes, err := s.listingClient.Get(ctx, listingURL)
	if err != nil {
		return result, err
	}

	if err := json.Unmarshal(respBytes, &result); err != nil {
		return result, err
	}

	var wg sync.WaitGroup
	for i := range result.Listings {
		wg.Add(1)
		go func(i int, listing *dtos.Listing) {
			defer wg.Done()
			userID := listing.UserID
			userURL := fmt.Sprintf("%s/users/%d", s.userServiceURL, userID)

			userBytes, err := s.userClient.Get(ctx, userURL)
			if err != nil {
				listing.User = &dtos.User{ID: userID, Name: "Unavailable"}
				return
			}

			var userResp dtos.UserServiceResponse
			if err := json.Unmarshal(userBytes, &userResp); err != nil {
				return
			}
			listing.User = &userResp.User
		}(i, &result.Listings[i])
	}

	wg.Wait()
	return result, nil
}

// CreateUser proxies a create-user request to the user service and returns the upstream response.
func (s *PublicService) CreateUser(ctx context.Context, req dtos.CreateUserRequest) (dtos.CreateUserResponse, error) {
	var result dtos.CreateUserResponse

	payload, err := json.Marshal(req)
	if err != nil {
		return result, err
	}

	upstream, err := s.userClient.Post(ctx, fmt.Sprintf("%s/users", s.userServiceURL), bytes.NewReader(payload), "application/json")
	if err != nil {
		return result, err
	}
	if len(upstream) > 0 {
		_ = json.Unmarshal(upstream, &result.User)
	}
	return result, nil
}

// CreateListing proxies a create-listing request to the listing service and returns the upstream response.
func (s *PublicService) CreateListing(ctx context.Context, req dtos.CreateListingRequest) (dtos.CreateListingResponse, error) {
	var result dtos.CreateListingResponse

	payload, err := json.Marshal(req)
	if err != nil {
		return result, err
	}

	upstream, err := s.listingClient.Post(ctx, fmt.Sprintf("%s/listings", s.listingServiceURL), bytes.NewReader(payload), "application/json")
	if err != nil {
		return result, err
	}
	if len(upstream) > 0 {
		_ = json.Unmarshal(upstream, &result.Listing)
	}
	return result, nil
}
