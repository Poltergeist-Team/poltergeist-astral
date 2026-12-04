package horizon

import "fmt"

// Error types for Horizon client
type ErrorType int

const (
	ErrTypeNotFound ErrorType = iota
	ErrTypeRateLimited
	ErrTypeUpstream
)

// HorizonError wraps error responses from Horizon
type HorizonError struct {
	Type       ErrorType
	StatusCode int
	Message    string
	RetryAfter string // For rate limit errors
}

func (e *HorizonError) Error() string {
	return e.Message
}

// NewNotFoundError creates a 404 error
func NewNotFoundError(account string) *HorizonError {
	return &HorizonError{
		Type:       ErrTypeNotFound,
		StatusCode: 404,
		Message:    fmt.Sprintf("account not found: %s", account),
	}
}

// NewRateLimitError creates a 429 error
func NewRateLimitError(retryAfter string) *HorizonError {
	return &HorizonError{
		Type:       ErrTypeRateLimited,
		StatusCode: 429,
		Message:    "rate limited by Horizon",
		RetryAfter: retryAfter,
	}
}

// NewUpstreamError creates a 5xx/timeout/network error
func NewUpstreamError(msg string) *HorizonError {
	return &HorizonError{
		Type:       ErrTypeUpstream,
		StatusCode: 500,
		Message:    msg,
	}
}
