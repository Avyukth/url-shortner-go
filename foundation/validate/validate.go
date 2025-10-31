package validate

import (
	"errors"
	"net/url"
	"strings"
)

var (
	// ErrURLTooLong is returned when URL exceeds maximum allowed length.
	ErrURLTooLong = errors.New("URL is too long")
	// ErrInvalidURL is returned when URL format is invalid.
	ErrInvalidURL = errors.New("invalid URL format")
	// ErrUnsupportedScheme is returned when URL scheme is not supported.
	ErrUnsupportedScheme = errors.New("unsupported URL scheme")
)

const (
	// MaxURLLength defines the maximum allowed URL length.
	MaxURLLength = 2048
)

// URL validates if the provided string is a valid URL.
func URL(rawURL string) error {
	if len(rawURL) > MaxURLLength {
		return ErrURLTooLong
	}

	if strings.TrimSpace(rawURL) == "" {
		return ErrInvalidURL
	}

	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return ErrInvalidURL
	}

	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return ErrUnsupportedScheme
	}

	if parsedURL.Host == "" {
		return ErrInvalidURL
	}

	return nil
}
