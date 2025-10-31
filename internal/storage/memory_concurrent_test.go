package storage

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestMemoryStore_ConcurrentOperations(t *testing.T) {
	store := NewMemoryStore()
	ctx := context.Background()

	// Test concurrent URL storage without race conditions
	t.Run("concurrent_store_operations", func(t *testing.T) {
		const numGoroutines = 100
		const urlsPerGoroutine = 10

		var wg sync.WaitGroup
		errors := make(chan error, numGoroutines*urlsPerGoroutine)

		// Launch multiple goroutines storing URLs concurrently
		for i := 0; i < numGoroutines; i++ {
			wg.Add(1)
			go func(goroutineID int) {
				defer wg.Done()

				for j := 0; j < urlsPerGoroutine; j++ {
					shortCode := fmt.Sprintf("test%d_%d", goroutineID, j)
					longURL := fmt.Sprintf("https://example.com/path/%d/%d", goroutineID, j)

					if err := store.Store(ctx, shortCode, longURL); err != nil {
						errors <- fmt.Errorf("goroutine %d, url %d: %w", goroutineID, j, err)
					}
				}
			}(i)
		}

		wg.Wait()
		close(errors)

		// Check for any errors
		for err := range errors {
			t.Errorf("Concurrent store error: %v", err)
		}

		// Verify all URLs were stored correctly
		expectedCount := numGoroutines * urlsPerGoroutine
		actualCount := len(store.urls)
		if actualCount != expectedCount {
			t.Errorf("Expected %d URLs stored, got %d", expectedCount, actualCount)
		}
	})

	// Test concurrent reads and writes
	t.Run("concurrent_read_write_operations", func(t *testing.T) {
		store := NewMemoryStore()
		const numReaders = 50
		const numWriters = 50
		const operationsPerGoroutine = 20

		var wg sync.WaitGroup
		errors := make(chan error, (numReaders+numWriters)*operationsPerGoroutine)

		// Pre-populate some data
		for i := 0; i < 100; i++ {
			shortCode := fmt.Sprintf("existing%d", i)
			longURL := fmt.Sprintf("https://existing.com/%d", i)
			store.Store(ctx, shortCode, longURL)
		}

		// Launch readers
		for i := 0; i < numReaders; i++ {
			wg.Add(1)
			go func(readerID int) {
				defer wg.Done()

				for j := 0; j < operationsPerGoroutine; j++ {
					shortCode := fmt.Sprintf("existing%d", j%100)
					_, err := store.Get(ctx, shortCode)
					if err != nil {
						errors <- fmt.Errorf("reader %d, operation %d: %w", readerID, j, err)
					}
				}
			}(i)
		}

		// Launch writers
		for i := 0; i < numWriters; i++ {
			wg.Add(1)
			go func(writerID int) {
				defer wg.Done()

				for j := 0; j < operationsPerGoroutine; j++ {
					shortCode := fmt.Sprintf("new%d_%d", writerID, j)
					longURL := fmt.Sprintf("https://new.com/%d/%d", writerID, j)

					if err := store.Store(ctx, shortCode, longURL); err != nil {
						errors <- fmt.Errorf("writer %d, operation %d: %w", writerID, j, err)
					}
				}
			}(i)
		}

		wg.Wait()
		close(errors)

		// Check for any errors
		for err := range errors {
			t.Errorf("Concurrent read/write error: %v", err)
		}
	})
}

func TestMemoryStore_ConcurrentDomainMetrics(t *testing.T) {
	store := NewMemoryStore()
	ctx := context.Background()

	t.Run("concurrent_domain_increment", func(t *testing.T) {
		const numGoroutines = 100
		const incrementsPerGoroutine = 50
		domains := []string{"example.com", "test.com", "demo.com"}

		var wg sync.WaitGroup
		errors := make(chan error, numGoroutines*incrementsPerGoroutine)

		// Launch multiple goroutines incrementing domain counts
		for i := 0; i < numGoroutines; i++ {
			wg.Add(1)
			go func(goroutineID int) {
				defer wg.Done()

				for j := 0; j < incrementsPerGoroutine; j++ {
					domain := domains[j%len(domains)]

					if err := store.IncrementDomain(ctx, domain); err != nil {
						errors <- fmt.Errorf("goroutine %d, increment %d: %w", goroutineID, j, err)
					}
				}
			}(i)
		}

		wg.Wait()
		close(errors)

		// Check for any errors
		for err := range errors {
			t.Errorf("Concurrent domain increment error: %v", err)
		}

		// Verify final counts are correct
		totalIncrements := numGoroutines * incrementsPerGoroutine
		expectedCountPerDomain := totalIncrements / len(domains)

		// Calculate actual total to verify no increments were lost
		actualTotal := 0
		for _, domain := range domains {
			if count, exists := store.domainCounts[domain]; exists {
				actualTotal += count
			}
		}

		if actualTotal != totalIncrements {
			t.Errorf("Total increments mismatch: expected %d, got %d", totalIncrements, actualTotal)
		}

		// Each domain should have approximately the same count
		for _, domain := range domains {
			if count, exists := store.domainCounts[domain]; !exists {
				t.Errorf("Domain %s not found in counts", domain)
			} else {
				// Allow for variance due to modulo distribution (about 5% tolerance)
				tolerance := expectedCountPerDomain / 20
				if tolerance < 50 {
					tolerance = 50
				}
				if count < expectedCountPerDomain-tolerance || count > expectedCountPerDomain+tolerance {
					t.Errorf("Domain %s: expected count around %d (±%d), got %d", domain, expectedCountPerDomain, tolerance, count)
				}
			}
		}
	})

	t.Run("concurrent_metrics_read_write", func(t *testing.T) {
		store := NewMemoryStore()
		const numReaders = 30
		const numWriters = 30
		const operationsPerGoroutine = 10

		var wg sync.WaitGroup
		errors := make(chan error, (numReaders+numWriters)*operationsPerGoroutine)

		// Pre-populate some domain data
		domains := []string{"pre1.com", "pre2.com", "pre3.com"}
		for _, domain := range domains {
			for i := 0; i < 10; i++ {
				store.IncrementDomain(ctx, domain)
			}
		}

		// Launch metric readers
		for i := 0; i < numReaders; i++ {
			wg.Add(1)
			go func(readerID int) {
				defer wg.Done()

				for j := 0; j < operationsPerGoroutine; j++ {
					_, err := store.GetTopDomains(ctx, 3)
					if err != nil {
						errors <- fmt.Errorf("metrics reader %d, operation %d: %w", readerID, j, err)
					}
				}
			}(i)
		}

		// Launch metric writers
		for i := 0; i < numWriters; i++ {
			wg.Add(1)
			go func(writerID int) {
				defer wg.Done()

				for j := 0; j < operationsPerGoroutine; j++ {
					domain := fmt.Sprintf("writer%d.com", writerID)

					if err := store.IncrementDomain(ctx, domain); err != nil {
						errors <- fmt.Errorf("metrics writer %d, operation %d: %w", writerID, j, err)
					}
				}
			}(i)
		}

		wg.Wait()
		close(errors)

		// Check for any errors
		for err := range errors {
			t.Errorf("Concurrent metrics read/write error: %v", err)
		}
	})
}

func TestMemoryStore_StressTest(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping stress test in short mode")
	}

	store := NewMemoryStore()
	ctx := context.Background()

	t.Run("high_load_stress_test", func(t *testing.T) {
		const duration = 2 * time.Second
		const numWorkers = 50

		var wg sync.WaitGroup
		stop := make(chan struct{})
		errors := make(chan error, 1000)
		operations := make(chan string, 1000)

		// Launch workers performing mixed operations
		for i := 0; i < numWorkers; i++ {
			wg.Add(1)
			go func(workerID int) {
				defer wg.Done()
				operationCount := 0

				for {
					select {
					case <-stop:
						return
					default:
						// Perform mixed operations
						switch operationCount % 4 {
						case 0: // Store operation
							shortCode := fmt.Sprintf("stress%d_%d", workerID, operationCount)
							longURL := fmt.Sprintf("https://stress.com/%d/%d", workerID, operationCount)

							if err := store.Store(ctx, shortCode, longURL); err != nil {
								select {
								case errors <- err:
								default:
								}
							} else {
								select {
								case operations <- "store":
								default:
								}
							}

						case 1: // Get operation
							shortCode := fmt.Sprintf("stress%d_%d", workerID, operationCount/4)
							_, err := store.Get(ctx, shortCode)
							if err == nil {
								select {
								case operations <- "get":
								default:
								}
							}

						case 2: // Domain increment
							domain := fmt.Sprintf("domain%d.com", workerID%10)
							if err := store.IncrementDomain(ctx, domain); err != nil {
								select {
								case errors <- err:
								default:
								}
							} else {
								select {
								case operations <- "increment":
								default:
								}
							}

						case 3: // Get top domains
							_, err := store.GetTopDomains(ctx, 3)
							if err != nil {
								select {
								case errors <- err:
								default:
								}
							} else {
								select {
								case operations <- "top_domains":
								default:
								}
							}
						}

						operationCount++
					}
				}
			}(i)
		}

		// Run for specified duration
		time.Sleep(duration)
		close(stop)
		wg.Wait()

		close(errors)
		close(operations)

		// Count operations and errors
		errorCount := 0
		operationCount := 0

		for range errors {
			errorCount++
		}

		for range operations {
			operationCount++
		}

		t.Logf("Stress test completed: %d operations, %d errors", operationCount, errorCount)

		// Should have very few errors under normal conditions
		if errorCount > operationCount/100 { // Allow up to 1% error rate
			t.Errorf("Too many errors during stress test: %d errors out of %d operations", errorCount, operationCount)
		}

		// Should perform a reasonable number of operations
		if operationCount < 1000 {
			t.Errorf("Too few operations performed: %d (expected at least 1000)", operationCount)
		}
	})
}

func TestMemoryStore_DeadlockPrevention(t *testing.T) {
	store := NewMemoryStore()
	ctx := context.Background()

	t.Run("no_deadlock_under_contention", func(t *testing.T) {
		const numGoroutines = 100
		const operationsPerGoroutine = 50

		var wg sync.WaitGroup
		done := make(chan struct{})

		// Launch goroutines that could potentially deadlock
		for i := 0; i < numGoroutines; i++ {
			wg.Add(1)
			go func(goroutineID int) {
				defer wg.Done()

				for j := 0; j < operationsPerGoroutine; j++ {
					// Mix of operations that acquire different lock types
					shortCode := fmt.Sprintf("deadlock%d_%d", goroutineID, j)
					longURL := fmt.Sprintf("https://deadlock.com/%d/%d", goroutineID, j)
					domain := fmt.Sprintf("deadlock%d.com", goroutineID%5)

					// Store (write lock)
					store.Store(ctx, shortCode, longURL)

					// Get (read lock)
					store.Get(ctx, shortCode)

					// Increment domain (write lock)
					store.IncrementDomain(ctx, domain)

					// Get top domains (read lock)
					store.GetTopDomains(ctx, 3)

					// Check existence (read lock)
					store.Exists(ctx, shortCode)

					// Get by long URL (read lock)
					store.GetByLongURL(ctx, longURL)
				}
			}(i)
		}

		// Set a timeout to detect deadlocks
		go func() {
			time.Sleep(10 * time.Second)
			select {
			case <-done:
				return
			default:
				t.Error("Potential deadlock detected - operations did not complete within timeout")
				return
			}
		}()

		wg.Wait()
		close(done)
	})
}
