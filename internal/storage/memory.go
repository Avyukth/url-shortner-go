package storage

import (
	"context"
	"errors"
	"sync"
)

// MemoryStore implements URLStore using in-memory storage.
type MemoryStore struct {
	mu            sync.RWMutex
	urls          map[string]string // shortCode -> longURL
	reverseUrls   map[string]string // longURL -> shortCode
	domainCounts  map[string]int    // domain -> count
}

// NewMemoryStore creates a new in-memory URL store.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		urls:         make(map[string]string),
		reverseUrls:  make(map[string]string),
		domainCounts: make(map[string]int),
	}
}

// Store saves a short code -> long URL mapping.
func (m *MemoryStore) Store(ctx context.Context, shortCode, longURL string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.urls[shortCode] = longURL
	m.reverseUrls[longURL] = shortCode
	return nil
}

// Get retrieves the long URL for a given short code.
func (m *MemoryStore) Get(ctx context.Context, shortCode string) (string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	longURL, exists := m.urls[shortCode]
	if !exists {
		return "", errors.New("not found")
	}
	return longURL, nil
}

// Exists checks if a short code already exists.
func (m *MemoryStore) Exists(ctx context.Context, shortCode string) (bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	_, exists := m.urls[shortCode]
	return exists, nil
}

// GetByLongURL retrieves existing short code for a long URL (for idempotency).
func (m *MemoryStore) GetByLongURL(ctx context.Context, longURL string) (string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	shortCode, exists := m.reverseUrls[longURL]
	if !exists {
		return "", errors.New("not found")
	}
	return shortCode, nil
}

// IncrementDomain increments the count for a domain.
func (m *MemoryStore) IncrementDomain(ctx context.Context, domain string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.domainCounts[domain]++
	return nil
}

// GetTopDomains returns top N domains by count.
func (m *MemoryStore) GetTopDomains(ctx context.Context, limit int) ([]DomainCount, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	// Convert map to slice and sort by count
	var domains []DomainCount
	for domain, count := range m.domainCounts {
		domains = append(domains, DomainCount{Domain: domain, Count: count})
	}

	// Simple bubble sort for small datasets (top 3)
	for i := 0; i < len(domains)-1; i++ {
		for j := 0; j < len(domains)-i-1; j++ {
			if domains[j].Count < domains[j+1].Count {
				domains[j], domains[j+1] = domains[j+1], domains[j]
			}
		}
	}

	// Return up to limit
	if len(domains) > limit {
		domains = domains[:limit]
	}

	return domains, nil
}