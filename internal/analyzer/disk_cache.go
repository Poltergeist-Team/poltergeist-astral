package analyzer

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/poltergeist-astral/poltergeist-astral/internal/normalize"
)

// DiskCache stores operation history on disk with TTL
type DiskCache struct {
	cacheDir string
	ttl      time.Duration
	mu       sync.RWMutex
}

// CachedOperations holds operation data with metadata
type CachedOperations struct {
	Network        string            `json:"network"`
	Account        string            `json:"account"`
	Operations     []normalize.Event `json:"operations"`
	OperationCount int               `json:"operation_count"`
	IsTruncated    bool              `json:"is_truncated"`
	CachedAt       time.Time         `json:"cached_at"`
	FetchedAt      time.Time         `json:"fetched_at"`
}

// NewDiskCache creates a new disk-based cache
func NewDiskCache(cacheDir string, ttl time.Duration) (*DiskCache, error) {
	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create cache directory: %w", err)
	}

	return &DiskCache{
		cacheDir: cacheDir,
		ttl:      ttl,
	}, nil
}

// cacheKey generates a cache key from network and account
func (dc *DiskCache) cacheKey(network, account string) string {
	return fmt.Sprintf("%s_%s.json", network, account)
}

// cachePath returns the full path to a cache file
func (dc *DiskCache) cachePath(network, account string) string {
	return filepath.Join(dc.cacheDir, dc.cacheKey(network, account))
}

// Get retrieves cached operations if available and not expired
func (dc *DiskCache) Get(network, account string) (*CachedOperations, error) {
	dc.mu.RLock()
	defer dc.mu.RUnlock()

	path := dc.cachePath(network, account)

	// Check if file exists
	fileInfo, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil // Cache miss
		}
		return nil, fmt.Errorf("failed to stat cache file: %w", err)
	}

	// Check if expired
	if time.Since(fileInfo.ModTime()) > dc.ttl {
		// Don't delete yet; let caller decide
		return nil, nil
	}

	// Read and parse cache file
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read cache file: %w", err)
	}

	var cached CachedOperations
	if err := json.Unmarshal(data, &cached); err != nil {
		return nil, fmt.Errorf("failed to parse cache file: %w", err)
	}

	return &cached, nil
}

// Set stores operations in cache
func (dc *DiskCache) Set(network, account string, operations []normalize.Event, operationCount int, isTruncated bool) error {
	dc.mu.Lock()
	defer dc.mu.Unlock()

	cached := CachedOperations{
		Network:        network,
		Account:        account,
		Operations:     operations,
		OperationCount: operationCount,
		IsTruncated:    isTruncated,
		CachedAt:       time.Now().UTC(),
		FetchedAt:      time.Now().UTC(),
	}

	data, err := json.MarshalIndent(cached, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal cache data: %w", err)
	}

	path := dc.cachePath(network, account)
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write cache file: %w", err)
	}

	return nil
}

// Delete removes a cache entry
func (dc *DiskCache) Delete(network, account string) error {
	dc.mu.Lock()
	defer dc.mu.Unlock()

	path := dc.cachePath(network, account)
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to delete cache file: %w", err)
	}

	return nil
}

// Clear removes all cache entries
func (dc *DiskCache) Clear() error {
	dc.mu.Lock()
	defer dc.mu.Unlock()

	entries, err := os.ReadDir(dc.cacheDir)
	if err != nil {
		return fmt.Errorf("failed to read cache directory: %w", err)
	}

	for _, entry := range entries {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".json" {
			path := filepath.Join(dc.cacheDir, entry.Name())
			if err := os.Remove(path); err != nil {
				return fmt.Errorf("failed to delete cache file %s: %w", path, err)
			}
		}
	}

	return nil
}

// CleanExpired removes expired cache entries
func (dc *DiskCache) CleanExpired() error {
	dc.mu.Lock()
	defer dc.mu.Unlock()

	entries, err := os.ReadDir(dc.cacheDir)
	if err != nil {
		return fmt.Errorf("failed to read cache directory: %w", err)
	}

	now := time.Now()
	for _, entry := range entries {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".json" {
			info, err := entry.Info()
			if err != nil {
				continue
			}

			if now.Sub(info.ModTime()) > dc.ttl {
				path := filepath.Join(dc.cacheDir, entry.Name())
				// Ignore remove errors; expired files will be retried on next cleanup
				_ = os.Remove(path)
			}
		}
	}

	return nil
}

// GetSize returns the total size of cache directory in bytes
func (dc *DiskCache) GetSize() (int64, error) {
	dc.mu.RLock()
	defer dc.mu.RUnlock()

	var totalSize int64
	entries, err := os.ReadDir(dc.cacheDir)
	if err != nil {
		return 0, fmt.Errorf("failed to read cache directory: %w", err)
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			info, err := entry.Info()
			if err != nil {
				continue
			}
			totalSize += info.Size()
		}
	}

	return totalSize, nil
}

// CacheStats holds cache statistics for disk operations.
type CacheStats struct {
	TotalEntries int64     `json:"total_entries"`
	TotalSize    int64     `json:"total_size_bytes"`
	OldestEntry  time.Time `json:"oldest_entry"`
	NewestEntry  time.Time `json:"newest_entry"`
}

// GetStats returns cache statistics
func (dc *DiskCache) GetStats() (*CacheStats, error) {
	dc.mu.RLock()
	defer dc.mu.RUnlock()

	entries, err := os.ReadDir(dc.cacheDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read cache directory: %w", err)
	}

	stats := &CacheStats{}
	var oldestTime, newestTime time.Time

	for _, entry := range entries {
		if !entry.IsDir() {
			info, err := entry.Info()
			if err != nil {
				continue
			}

			stats.TotalEntries++
			stats.TotalSize += info.Size()

			modTime := info.ModTime()
			if oldestTime.IsZero() || modTime.Before(oldestTime) {
				oldestTime = modTime
			}
			if newestTime.IsZero() || modTime.After(newestTime) {
				newestTime = modTime
			}
		}
	}

	stats.OldestEntry = oldestTime
	stats.NewestEntry = newestTime

	return stats, nil
}
