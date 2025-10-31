package storage

import (
	"context"
	"errors"
	"sync"
)

// MemoryStore implements URLStore using in-memory storage.
type MemoryStore struct {
	mu   sync.RWMutex
	urls map[string]string
}

// NewMemoryStore creates a new in-memory URL store.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		urls: make(map[string]string),
	}
}

// Store saves a short code -> long URL mapping.
func (m *MemoryStore) Store(ctx context.Context, shortCode, longURL string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.urls[shortCode] = longURL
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