// Package backend provides the ADAPTER that implements the BackendClient port.
//
// An adapter is the "plug" that fits into a "port" (interface).
// This particular adapter uses a plain net/http client to forward
// transaction requests to whatever backend URL is configured.
package backend

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gauthambinu/pos-transport/internal/domain"
)

// HTTPBackendClient is the concrete adapter that satisfies the
// ports.BackendClient interface by making real HTTP calls.
type HTTPBackendClient struct {
	// baseURL is the backend's address, e.g. "http://localhost:4000"
	baseURL string

	// client is Go's built-in HTTP client.
	// We set a timeout so we don't hang forever if the backend is slow.
	client *http.Client
}

// NewHTTPBackendClient creates a ready-to-use backend client.
//
// Why a constructor function?
//   - It lets us set sensible defaults (like the timeout) in one place.
//   - Callers don't need to know about internal fields.
func NewHTTPBackendClient(baseURL string) *HTTPBackendClient {
	return &HTTPBackendClient{
		baseURL: baseURL,
		client: &http.Client{
			Timeout: 10 * time.Second, // fail fast if backend doesn't respond
		},
	}
}

// ForwardTransaction sends the transaction request to the backend and
// returns the parsed response.
//
// Flow:
//  1. Marshal the domain request into JSON bytes.
//  2. Build an HTTP POST request to the backend endpoint.
//  3. Fire the request.
//  4. Read & unmarshal the backend's JSON response.
//  5. Return it as a domain.TransactionResponse.
func (c *HTTPBackendClient) ForwardTransaction(req domain.TransactionRequest) ([]byte, error) {

	// Step 1 — Convert the Go struct to JSON bytes.
	jsonBody, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Step 2 — Build the HTTP request.
	// We always POST to /api/v1/lifecycle on the backend for now.
	url := c.baseURL + "/api/v1/lifecycle"
	httpReq, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	// Step 3 — Send it.
	httpResp, err := c.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("backend call failed: %w", err)
	}
	defer httpResp.Body.Close() // always close the body to avoid resource leaks

	// Step 4 — Read the raw bytes from the response body.
	body, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read backend response: %w", err)
	}

	// Step 5 — Check for non-2xx status codes.
	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		return nil, fmt.Errorf("backend returned status %d: %s", httpResp.StatusCode, string(body))
	}

	// Return the raw HTTP response body directly
	return body, nil
}

// GetPushChannel returns nil for HTTP since HTTP doesn't support pushing
func (c *HTTPBackendClient) GetPushChannel() chan []byte {
	return nil
}
