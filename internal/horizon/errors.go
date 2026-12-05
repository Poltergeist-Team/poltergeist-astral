package horizon

import "fmt"

// ErrorType represents the type of Horizon API error.
type ErrorType int

// Error type constants.
const (
	ErrTypeNotFound ErrorType = iota
	ErrTypeRateLimited
	ErrTypeUpstream
)

// Error wraps error responses from Horizon.
type Error struct {
	Type       ErrorType
	StatusCode int
	Message    string
	RetryAfter string // For rate limit errors
}

func (e *Error) Error() string {
	return e.Message
}

// NewNotFoundError creates a 404 error
func NewNotFoundError(account string) *Error {
	return &Error{
		Type:       ErrTypeNotFound,
		StatusCode: 404,
		Message:    fmt.Sprintf("account not found: %s", account),
	}
}

// NewRateLimitError creates a 429 error
func NewRateLimitError(retryAfter string) *Error {
	return &Error{
		Type:       ErrTypeRateLimited,
		StatusCode: 429,
		Message:    "rate limited by Horizon",
		RetryAfter: retryAfter,
	}
}

// NewUpstreamError creates a 5xx/timeout/network error
func NewUpstreamError(msg string) *Error {
	return &Error{
		Type:       ErrTypeUpstream,
		StatusCode: 500,
		Message:    msg,
	}
}
