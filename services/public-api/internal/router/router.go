package router

import (
	"github.com/harri88/property-backend-monorepo/services/public-api/internal/adapter"
	"github.com/harri88/property-backend-monorepo/services/public-api/internal/api"
	"github.com/harri88/property-backend-monorepo/services/public-api/internal/service"
	"github.com/labstack/echo/v4"
)

// RegisterRoutes wires HTTP handlers onto the Echo instance.
func RegisterRoutes(e *echo.Echo, listingServiceURL, userServiceURL string, listingClient, userClient *adapter.ResilientClient) {
	svc := service.NewPublicService(listingServiceURL, userServiceURL, listingClient, userClient)
	api.RegisterAPI(e, svc)
}
