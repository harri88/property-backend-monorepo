package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/labstack/echo/v4"
	"golang.org/x/time/rate"
)

// RateLimiterConfig defines the limiter settings
type RateLimiterConfig struct {
	Limit rate.Limit
	Burst int
}

// SimpleIPRateLimiter holds the limiter map
type SimpleIPRateLimiter struct {
	limiters map[string]*rate.Limiter
	mu       *sync.RWMutex
	config   RateLimiterConfig
}

func NewSimpleIPRateLimiter(config RateLimiterConfig) *SimpleIPRateLimiter {
	return &SimpleIPRateLimiter{
		limiters: make(map[string]*rate.Limiter),
		mu:       &sync.RWMutex{},
		config:   config,
	}
}

// GetLimiter retrieves or creates a limiter for a given key (IP address)
func (i *SimpleIPRateLimiter) GetLimiter(key string) *rate.Limiter {
	i.mu.RLock()
	limiter, exists := i.limiters[key]
	i.mu.RUnlock()

	if !exists {
		i.mu.Lock()
		limiter = rate.NewLimiter(i.config.Limit, i.config.Burst)
		i.limiters[key] = limiter
		i.mu.Unlock()
	}
	return limiter
}

// RateLimitMiddleware creates the Echo middleware function
func RateLimitMiddleware(config RateLimiterConfig) echo.MiddlewareFunc {
	limiter := NewSimpleIPRateLimiter(config)

	// Cleanup routine to remove old limiters (optional but recommended)
	go func() {
		for {
			time.Sleep(time.Minute * 5)
			limiter.mu.Lock()
			// In a real scenario, you'd track last access time, but for simplicity:
			// Just ensure this map doesn't grow infinitely in a short demo.
			limiter.limiters = make(map[string]*rate.Limiter)
			limiter.mu.Unlock()
		}
	}()

	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// Use client IP as the rate limiting key
			ip := c.RealIP()
			l := limiter.GetLimiter(ip)

			if !l.Allow() {
				// Too many requests: HTTP 429
				return c.JSON(http.StatusTooManyRequests, map[string]string{"error": "Rate limit exceeded"})
			}
			return next(c)
		}
	}
}
