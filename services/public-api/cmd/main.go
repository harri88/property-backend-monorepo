package main

import (
	"os"
	"time"

	m "github.com/harri88/property-backend-monorepo/services/public-api/internal/middleware"

	"github.com/harri88/property-backend-monorepo/services/public-api/internal/adapter"
	"github.com/harri88/property-backend-monorepo/services/public-api/internal/router"

	_ "github.com/harri88/property-backend-monorepo/services/public-api/docs"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	echoSwagger "github.com/swaggo/echo-swagger"
	"golang.org/x/time/rate"
)

func main() {
	e := echo.New()

	// --- Initialization ---
	listingServiceURL := os.Getenv("LISTING_SERVICE_URL")
	userServiceURL := os.Getenv("USER_SERVICE_URL")

	// Initialize Resilient Clients for downstream services
	listingClient := adapter.NewResilientClient("ListingBreaker")
	userClient := adapter.NewResilientClient("UserBreaker")

	// --- Middleware ---
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	// Rate Limiter: Allows 5 requests per second, with a burst of 10
	limiterConfig := m.RateLimiterConfig{
		Limit: (rate.Every(200 * time.Millisecond)), // 5 requests per second
		Burst: 10,
	}
	e.Use(m.RateLimitMiddleware(limiterConfig))

	// Register routes from router package
	router.RegisterRoutes(e, listingServiceURL, userServiceURL, listingClient, userClient)

	// Swagger UI (auto-generated docs)
	e.GET("/swagger/*", echoSwagger.WrapHandler)

	e.Logger.Fatal(e.Start(":9000"))
}
