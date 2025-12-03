package adapter

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/sony/gobreaker"
)

// HTTPClient defines the interface for making HTTP requests.
type HTTPClient interface {
	Get(ctx context.Context, url string) ([]byte, error)
	Post(ctx context.Context, url string, body io.Reader, contentType string) ([]byte, error)
}

// ResilientClient wraps the standard net/http client with a Circuit Breaker.
type ResilientClient struct {
	cb *gobreaker.CircuitBreaker
}

func NewResilientClient(name string) *ResilientClient {
	// Settings for the Circuit Breaker
	var st gobreaker.Settings
	st.Name = name
	st.Timeout = 5 * time.Second // How long the open state lasts

	// ReadyToTrip: When does the circuit open?
	// If more than 3 requests fail, and the failure ratio exceeds 60%, trip the circuit.
	st.ReadyToTrip = func(counts gobreaker.Counts) bool {
		failureRatio := float64(counts.TotalFailures) / float64(counts.Requests)
		return counts.Requests >= 3 && failureRatio >= 0.6
	}

	return &ResilientClient{
		cb: gobreaker.NewCircuitBreaker(st),
	}
}

// Get executes an HTTP GET request wrapped by the Circuit Breaker.
func (c *ResilientClient) Get(ctx context.Context, url string) ([]byte, error) {
	// Execute the request via the Circuit Breaker.
	body, err := c.cb.Execute(func() (interface{}, error) {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return nil, err // Failure counts toward tripping the circuit
		}
		defer resp.Body.Close()

		if resp.StatusCode >= 500 {
			// Explicitly fail for 5xx responses to trip the circuit
			return nil, fmt.Errorf("upstream service returned status code: %d", resp.StatusCode)
		}

		return io.ReadAll(resp.Body)
	})

	if err != nil {
		// This includes errors from the breaker (e.g., ErrOpenState)
		return nil, err
	}
	return body.([]byte), nil
}

// Post executes an HTTP POST request wrapped by the Circuit Breaker.
func (c *ResilientClient) Post(ctx context.Context, url string, body io.Reader, contentType string) ([]byte, error) {
	// ... (Implementation is similar to Get, wrapping the POST logic)
	// For brevity, we focus on the core usage here:
	result, err := c.cb.Execute(func() (interface{}, error) {
		req, _ := http.NewRequestWithContext(ctx, http.MethodPost, url, body)
		req.Header.Set("Content-Type", contentType)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()

		if resp.StatusCode >= 500 {
			return nil, fmt.Errorf("upstream service returned status code: %d", resp.StatusCode)
		}
		return io.ReadAll(resp.Body)
	})
	if err != nil {
		return nil, err
	}
	return result.([]byte), nil
}
