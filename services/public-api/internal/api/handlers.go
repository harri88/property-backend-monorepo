package api

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/harri88/property-backend-monorepo/services/public-api/internal/dtos"
	"github.com/harri88/property-backend-monorepo/services/public-api/internal/service"
	"github.com/labstack/echo/v4"
)

// RegisterAPI registers HTTP handlers that map Echo requests to DTOs and call service methods.
func RegisterAPI(e *echo.Echo, svc *service.PublicService) {
	// GET /public-api/listings
	e.GET("/public-api/listings", getListingsHandler(svc))

	// POST /public-api/users
	e.POST("/public-api/users", createUserHandler(svc))

	// POST /public-api/listings
	e.POST("/public-api/listings", createListingHandler(svc))
}

// GetListings godoc
// @Summary Get listings
// @Description Retrieve paginated listings and enrich with user data
// @Tags Listings
// @Accept json
// @Produce json
// @Param page_num query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(10)
// @Param user_id query string false "Filter by user id"
// @Success 200 {object} dtos.ListingServiceResponse
// @Failure 503 {object} map[string]string
// @Router /public-api/listings [get]
func getListingsHandler(svc *service.PublicService) echo.HandlerFunc {
	return func(c echo.Context) error {
		ctx := c.Request().Context()

		pageNumStr := c.QueryParam("page_num")
		pageSizeStr := c.QueryParam("page_size")
		userID := c.QueryParam("user_id")

		if pageNumStr == "" {
			pageNumStr = "1"
		}
		if pageSizeStr == "" {
			pageSizeStr = "10"
		}

		pageNum, err := strconv.Atoi(pageNumStr)
		if err != nil || pageNum < 1 {
			pageNum = 1
		}
		pageSize, err := strconv.Atoi(pageSizeStr)
		if err != nil || pageSize < 1 {
			pageSize = 10
		}

		req := dtos.GetListingsRequest{PageNum: pageNum, PageSize: pageSize, UserID: userID}
		resp, err := svc.GetAggregatedListings(ctx, req)
		if err != nil {
			c.Logger().Error("Get listings failed:", err)
			return c.JSON(http.StatusServiceUnavailable, map[string]string{"error": "Listing Service is unavailable or timed out."})
		}
		return c.JSON(http.StatusOK, resp)
	}
}

// CreateListing godoc
// @Summary Create a listing
// @Description Create a new listing by proxying to the listing service
// @Tags Listings
// @Accept json
// @Produce json
// @Param body body dtos.CreateListingRequest true "Create listing request"
// @Success 201 {object} dtos.CreateListingResponse
// @Failure 400 {object} map[string]string
// @Failure 503 {object} map[string]string
// @Router /public-api/listings [post]
func createListingHandler(svc *service.PublicService) echo.HandlerFunc {
	return func(c echo.Context) error {
		ctx := c.Request().Context()

		var req dtos.CreateListingRequest
		if err := c.Bind(&req); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body."})
		}

		resp, err := svc.CreateListing(ctx, req)
		if err != nil {
			c.Logger().Error("Create listing failed:", err)
			return c.JSON(http.StatusServiceUnavailable, map[string]string{"error": "Listing Service is unavailable or timed out."})
		}
		return c.JSON(http.StatusCreated, resp)
	}
}

// CreateUser godoc
// @Summary Create a user
// @Description Create a new user by proxying to the user service
// @Tags Users
// @Accept json
// @Produce json
// @Param body body dtos.CreateUserRequest true "Create user request"
// @Success 201 {object} dtos.CreateUserResponse
// @Failure 400 {object} map[string]string
// @Failure 503 {object} map[string]string
// @Router /public-api/users [post]
func createUserHandler(svc *service.PublicService) echo.HandlerFunc {
	return func(c echo.Context) error {
		ctx := c.Request().Context()

		var req dtos.CreateUserRequest
		if err := c.Bind(&req); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body."})
		}

		resp, err := svc.CreateUser(ctx, req)
		fmt.Println("CreateUser response:", resp)
		if err != nil {
			c.Logger().Error("Create user failed:", err)
			return c.JSON(http.StatusServiceUnavailable, map[string]string{"error": "User Service is unavailable or timed out."})
		}
		return c.JSON(http.StatusCreated, resp)
	}
}
