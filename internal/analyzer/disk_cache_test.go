package analyzer

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/poltergeist-astral/poltergeist-astral/internal/normalize"
)

func TestDiskCacheNewCreatesDirectory(t *testing.T) {
	tmpDir := filepath.Join(t.TempDir(), "cache")
	cache, err := NewDiskCache(tmpDir, 1*time.Hour)
	if err != nil {
		t.Fatalf("NewDiskCache failed: %v", err)
	}

	if cache == nil {
		t.Error("Expected cache, got nil")
	}

	if _, err := os.Stat(tmpDir); err != nil {
		t.Errorf("Cache directory not created: %v", err)
	}
}

func TestDiskCacheSetAndGet(t *testing.T) {
	tmpDir := t.TempDir()
	cache, err := NewDiskCache(tmpDir, 1*time.Hour)
	if err != nil {
		t.Fatalf("NewDiskCache failed: %v", err)
	}

	operations := []normalize.Event{
		{
			Src:    "account_a",
			Dst:    "account_b",
			Action: "payment",
			Amount: "100",
			Time:   time.Now(),
		},
	}

	err = cache.Set("testnet", "GA7V...", operations, 1, false)
	if err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	cached, err := cache.Get("testnet", "GA7V...")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}

	if cached == nil {
		t.Error("Expected cached data, got nil")
	}

	if len(cached.Operations) != 1 {
		t.Errorf("Expected 1 operation, got %d", len(cached.Operations))
	}

	if cached.Operations[0].Amount != "100" {
		t.Errorf("Expected amount 100, got %s", cached.Operations[0].Amount)
	}
}

func TestDiskCacheMiss(t *testing.T) {
	tmpDir := t.TempDir()
	cache, err := NewDiskCache(tmpDir, 1*time.Hour)
	if err != nil {
		t.Fatalf("NewDiskCache failed: %v", err)
	}

	cached, err := cache.Get("testnet", "MISSING_ACCOUNT")
	if err != nil {
		t.Fatalf("Get should not error on miss: %v", err)
	}

	if cached != nil {
		t.Error("Expected nil for cache miss")
	}
}

func TestDiskCacheExpiry(t *testing.T) {
	tmpDir := t.TempDir()
	cache, err := NewDiskCache(tmpDir, 50*time.Millisecond)
	if err != nil {
		t.Fatalf("NewDiskCache failed: %v", err)
	}

	operations := []normalize.Event{
		{Src: "a", Dst: "b", Action: "payment", Amount: "50", Time: time.Now()},
	}

	err = cache.Set("testnet", "GA7V...", operations, 1, false)
	if err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	// Should be cached immediately
	cached, err := cache.Get("testnet", "GA7V...")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if cached == nil {
		t.Error("Expected cached data before expiry")
	}

	// Wait for expiry
	time.Sleep(100 * time.Millisecond)

	// Should be expired
	cached, err = cache.Get("testnet", "GA7V...")
	if err != nil {
		t.Fatalf("Get should not error: %v", err)
	}
	if cached != nil {
		t.Error("Expected nil after expiry")
	}
}

func TestDiskCacheDelete(t *testing.T) {
	tmpDir := t.TempDir()
	cache, err := NewDiskCache(tmpDir, 1*time.Hour)
	if err != nil {
		t.Fatalf("NewDiskCache failed: %v", err)
	}

	operations := []normalize.Event{
		{Src: "a", Dst: "b", Action: "payment", Amount: "75", Time: time.Now()},
	}

	err = cache.Set("testnet", "GA7V...", operations, 1, false)
	if err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	// Verify it's cached
	cached, _ := cache.Get("testnet", "GA7V...")
	if cached == nil {
		t.Fatal("Expected cached data before delete")
	}

	// Delete
	err = cache.Delete("testnet", "GA7V...")
	if err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	// Should be gone
	cached, _ = cache.Get("testnet", "GA7V...")
	if cached != nil {
		t.Error("Expected nil after delete")
	}
}

func TestDiskCacheClear(t *testing.T) {
	tmpDir := t.TempDir()
	cache, err := NewDiskCache(tmpDir, 1*time.Hour)
	if err != nil {
		t.Fatalf("NewDiskCache failed: %v", err)
	}

	// Set multiple entries with valid test accounts
	testAccounts := []string{
		"GBRPYHIL2CI3WHZDTOOQFC6EB4CGQWF57JSXGW4733FOALXIANSLL2LI",
		"GDEMOTESTDEMOTESTDEMOTESTDEMOTESTDEMOTESTDEMOTESTTFXLK23",
		"GDEMOTESTDEMOTESTDEMOTESTDEMOTESTDEMOTESTDEMOTESTTFXLK24",
	}
	for _, account := range testAccounts {
		err = cache.Set("testnet", account, []normalize.Event{}, 0, false)
		if err != nil {
			t.Fatalf("Set failed: %v", err)
		}
	}

	err = cache.Clear()
	if err != nil {
		t.Fatalf("Clear failed: %v", err)
	}

	// Directory should be empty
	entries, err := os.ReadDir(tmpDir)
	if err != nil {
		t.Fatalf("ReadDir failed: %v", err)
	}

	if len(entries) != 0 {
		t.Errorf("Expected empty directory after clear, got %d entries", len(entries))
	}
}

func TestDiskCacheCleanExpired(t *testing.T) {
	tmpDir := t.TempDir()
	cache, err := NewDiskCache(tmpDir, 50*time.Millisecond)
	if err != nil {
		t.Fatalf("NewDiskCache failed: %v", err)
	}

	// Set entry
	err = cache.Set("testnet", "GA7V1", []normalize.Event{}, 0, false)
	if err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	// Wait for expiry
	time.Sleep(100 * time.Millisecond)

	// Set another (non-expired) entry
	cache2, _ := NewDiskCache(tmpDir, 1*time.Hour)
	if err := cache2.Set("testnet", "GA7V2", []normalize.Event{}, 0, false); err != nil {
		t.Fatalf("cache2.Set failed: %v", err)
	}

	// Clean expired
	err = cache.CleanExpired()
	if err != nil {
		t.Fatalf("CleanExpired failed: %v", err)
	}

	// GA7V1 should be gone
	cached, _ := cache.Get("testnet", "GA7V1")
	if cached != nil {
		t.Error("Expected expired entry to be deleted")
	}

	// GA7V2 should remain
	cached, _ = cache.Get("testnet", "GA7V2")
	if cached == nil {
		t.Error("Expected non-expired entry to remain")
	}
}

func TestDiskCacheGetSize(t *testing.T) {
	tmpDir := t.TempDir()
	cache, err := NewDiskCache(tmpDir, 1*time.Hour)
	if err != nil {
		t.Fatalf("NewDiskCache failed: %v", err)
	}

	// Initially empty
	size, err := cache.GetSize()
	if err != nil {
		t.Fatalf("GetSize failed: %v", err)
	}
	if size != 0 {
		t.Errorf("Expected size 0 for empty cache, got %d", size)
	}

	// Add entry
	err = cache.Set("testnet", "GA7V...", []normalize.Event{}, 0, false)
	if err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	size, err = cache.GetSize()
	if err != nil {
		t.Fatalf("GetSize failed: %v", err)
	}
	if size == 0 {
		t.Error("Expected non-zero size after adding entry")
	}
}

func TestDiskCacheGetStats(t *testing.T) {
	tmpDir := t.TempDir()
	cache, err := NewDiskCache(tmpDir, 1*time.Hour)
	if err != nil {
		t.Fatalf("NewDiskCache failed: %v", err)
	}

	// Add entries
	err = cache.Set("testnet", "GA7V1", []normalize.Event{}, 0, false)
	if err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	time.Sleep(10 * time.Millisecond)

	err = cache.Set("testnet", "GA7V2", []normalize.Event{}, 0, false)
	if err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	stats, err := cache.GetStats()
	if err != nil {
		t.Fatalf("GetStats failed: %v", err)
	}

	if stats.TotalEntries != 2 {
		t.Errorf("Expected 2 entries, got %d", stats.TotalEntries)
	}

	if stats.TotalSize == 0 {
		t.Error("Expected non-zero size")
	}

	if stats.OldestEntry.IsZero() {
		t.Error("Expected non-zero OldestEntry")
	}

	if stats.NewestEntry.IsZero() {
		t.Error("Expected non-zero NewestEntry")
	}

	if stats.NewestEntry.Before(stats.OldestEntry) {
		t.Error("NewestEntry should be after OldestEntry")
	}
}

func TestDiskCacheMultipleAccounts(t *testing.T) {
	tmpDir := t.TempDir()
	cache, err := NewDiskCache(tmpDir, 1*time.Hour)
	if err != nil {
		t.Fatalf("NewDiskCache failed: %v", err)
	}

	// Set for different accounts
	if err := cache.Set("testnet", "GA7V1", []normalize.Event{{Amount: "100"}}, 1, false); err != nil {
		t.Fatalf("Set GA7V1 testnet failed: %v", err)
	}
	if err := cache.Set("testnet", "GA7V2", []normalize.Event{{Amount: "200"}}, 1, false); err != nil {
		t.Fatalf("Set GA7V2 testnet failed: %v", err)
	}
	if err := cache.Set("mainnet", "GA7V1", []normalize.Event{{Amount: "300"}}, 1, false); err != nil {
		t.Fatalf("Set GA7V1 mainnet failed: %v", err)
	}

	// Retrieve and verify
	c1, _ := cache.Get("testnet", "GA7V1")
	if c1.Operations[0].Amount != "100" {
		t.Error("testnet GA7V1 data mismatch")
	}

	c2, _ := cache.Get("testnet", "GA7V2")
	if c2.Operations[0].Amount != "200" {
		t.Error("testnet GA7V2 data mismatch")
	}

	c3, _ := cache.Get("mainnet", "GA7V1")
	if c3.Operations[0].Amount != "300" {
		t.Error("mainnet GA7V1 data mismatch")
	}
}

func TestDiskCacheDeleteNonexistent(t *testing.T) {
	tmpDir := t.TempDir()
	cache, err := NewDiskCache(tmpDir, 1*time.Hour)
	if err != nil {
		t.Fatalf("NewDiskCache failed: %v", err)
	}

	// Delete non-existent should not error
	err = cache.Delete("testnet", "NONEXISTENT")
	if err != nil {
		t.Fatalf("Delete should not error on nonexistent: %v", err)
	}
}

func TestDiskCacheTruncatedFlag(t *testing.T) {
	tmpDir := t.TempDir()
	cache, err := NewDiskCache(tmpDir, 1*time.Hour)
	if err != nil {
		t.Fatalf("NewDiskCache failed: %v", err)
	}

	err = cache.Set("testnet", "GA7V...", []normalize.Event{}, 500, true)
	if err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	cached, err := cache.Get("testnet", "GA7V...")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}

	if !cached.IsTruncated {
		t.Error("Expected IsTruncated to be true")
	}

	if cached.OperationCount != 500 {
		t.Errorf("Expected OperationCount 500, got %d", cached.OperationCount)
	}
}
