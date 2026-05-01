package firecrawl

import (
	"errors"
	"fmt"
)

// Sentinel errors. All non-2xx responses are wrapped so callers can use
// either [errors.Is] for programmatic dispatch or [errors.As] to extract
// the structured [*APIError] for inspection:
//
//	if errors.Is(err, firecrawl.ErrUnauthorized)        { /* bad API key */ }
//	if errors.Is(err, firecrawl.ErrInsufficientCredits) { /* top up */ }
//	if errors.Is(err, firecrawl.ErrRateLimited)         { /* slow down */ }
//
//	var apiErr *firecrawl.APIError
//	if errors.As(err, &apiErr) { fmt.Println(apiErr.StatusCode, apiErr.Code) }
var (
	ErrMissingAPIKey       = errors.New("firecrawl: api key is required")
	ErrInvalidParams       = errors.New("firecrawl: invalid or missing required parameters")
	ErrRequestFailed       = errors.New("firecrawl: HTTP request failed")
	ErrUnauthorized        = errors.New("firecrawl: unauthorized — check API key")
	ErrForbidden           = errors.New("firecrawl: forbidden")
	ErrNotFound            = errors.New("firecrawl: resource not found")
	ErrInsufficientCredits = errors.New("firecrawl: insufficient credits")
	ErrRateLimited         = errors.New("firecrawl: rate limited")
	ErrTimeout             = errors.New("firecrawl: request timed out")
	ErrServerError         = errors.New("firecrawl: server error")
)

// APIError carries structured detail from a non-2xx response. It wraps a
// sentinel from this package so [errors.Is], [errors.As], and [errors.Unwrap]
// all behave intuitively.
type APIError struct {
	StatusCode int    `json:"status_code"`
	Code       string `json:"code,omitempty"`
	Message    string `json:"message,omitempty"`
	Body       string `json:"body,omitempty"`

	// sentinel is the package-level sentinel this API error maps to (e.g.
	// [ErrUnauthorized] for HTTP 401). Used by [APIError.Is] and
	// [APIError.Unwrap]. May be nil for status codes that don't have a
	// dedicated sentinel.
	sentinel error
}

// Error implements the error interface.
func (e *APIError) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("firecrawl: HTTP %d (%s): %s", e.StatusCode, e.Code, e.Message)
	}
	return fmt.Sprintf("firecrawl: HTTP %d: %s", e.StatusCode, e.Message)
}

// Unwrap returns the package-level sentinel this APIError represents (or nil
// for status codes without one), so [errors.Is] / [errors.Unwrap] both work.
func (e *APIError) Unwrap() error { return e.sentinel }
