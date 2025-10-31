package middleware

import (
	"net/http"
	"net/url"
)

// ValidateURL provides URL validation utilities.
func ValidateURL(longURL string) error {
	if longURL == "" {
		return &ValidationError{Message: "long_url is required"}
	}

	if len(longURL) > 2048 {
		return &ValidationError{Message: "URL too long (max 2048 characters)"}
	}

	parsed, err := url.Parse(longURL)
	if err != nil {
		return &ValidationError{Message: "invalid URL format"}
	}

	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return &ValidationError{Message: "only HTTP and HTTPS URLs are supported"}
	}

	return nil
}

// ValidationError represents a validation error.
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

// RequestSizeLimit limits request body size.
func RequestSizeLimit(maxBytes int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
			next.ServeHTTP(w, r)
		})
	}
}