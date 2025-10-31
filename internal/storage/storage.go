package storage

import "context"

// URLStore defines the interface for URL storage operations.
type URLStore interface {
	// Store saves a short code -> long URL mapping
	Store(ctx context.Context, shortCode, longURL string) error

	// Get retrieves the long URL for a given short code
	Get(ctx context.Context, shortCode string) (string, error)

	// Exists checks if a short code already exists
	Exists(ctx context.Context, shortCode string) (bool, error)

	// GetByLongURL retrieves existing short code for a long URL (for idempotency)
	GetByLongURL(ctx context.Context, longURL string) (string, error)

	// IncrementDomain increments the count for a domain
	IncrementDomain(ctx context.Context, domain string) error

	// GetTopDomains returns top N domains by count
	GetTopDomains(ctx context.Context, limit int) ([]DomainCount, error)
}

// DomainCount represents domain and its usage count.
type DomainCount struct {
	Domain string
	Count  int
}

// ErrNotFound is returned when a short code is not found.
var ErrNotFound = context.DeadlineExceeded // Temporary, will be proper error later
