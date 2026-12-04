package analyzer

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/poltergeist-astral/poltergeist-astral/internal/horizon"
	"github.com/poltergeist-astral/poltergeist-astral/internal/normalize"
	"github.com/poltergeist-astral/poltergeist-astral/internal/result"
	"github.com/poltergeist-astral/poltergeist-astral/internal/rules"
	"github.com/poltergeist-astral/poltergeist-astral/internal/stellar"
)

// Analyzer orchestrates the analysis pipeline
type Analyzer struct {
	horizonClient *horizon.Client
	rulesConfig   rules.Config
	cacheTTL      time.Duration
	cache         map[string]*cacheEntry
	cacheMu       sync.RWMutex
}

type cacheEntry struct {
	result *result.AnalysisResult
	expiry time.Time
}

// NewAnalyzer creates a new analyzer
func NewAnalyzer(horizonClient *horizon.Client, rulesConfig rules.Config, cacheTTL time.Duration) *Analyzer {
	return &Analyzer{
		horizonClient: horizonClient,
		rulesConfig:   rulesConfig,
		cacheTTL:      cacheTTL,
		cache:         make(map[string]*cacheEntry),
	}
}

// Analyze analyzes an account
func (a *Analyzer) Analyze(ctx context.Context, network, account string, maxOps int) (*result.AnalysisResult, error) {
	// Validate account
	if err := stellar.ValidateAccount(account); err != nil {
		return nil, fmt.Errorf("invalid account: %v", err)
	}

	// Check cache
	cacheKey := network + ":" + account
	a.cacheMu.RLock()
	if entry, ok := a.cache[cacheKey]; ok && time.Now().Before(entry.expiry) {
		a.cacheMu.RUnlock()
		return entry.result, nil
	}
	a.cacheMu.RUnlock()

	// Fetch operations
	ops, scanned, truncated, err := a.horizonClient.FetchOperations(ctx, network, account, maxOps)
	if err != nil {
		return nil, fmt.Errorf("fetch failed: %w", err)
	}

	// Normalize
	events := normalize.Normalize(ops)

	// Apply rules
	engine := rules.NewEngine(a.rulesConfig)
	matches := engine.Evaluate(events)

	// Build result
	builder := result.NewBuilder(account, network, scanned, truncated, events, matches)
	res := builder.Build("stellar_account")

	// Validate
	if err := result.Validate(res); err != nil {
		return nil, fmt.Errorf("result validation failed: %w", err)
	}

	// Cache
	a.cacheMu.Lock()
	a.cache[cacheKey] = &cacheEntry{
		result: res,
		expiry: time.Now().Add(a.cacheTTL),
	}
	a.cacheMu.Unlock()

	return res, nil
}

// GetRulesConfig returns the current rule configuration.
func (a *Analyzer) GetRulesConfig() rules.Config {
	a.cacheMu.RLock()
	defer a.cacheMu.RUnlock()
	return a.rulesConfig
}

// SetRulesConfig sets the rule configuration and clears the cache.
func (a *Analyzer) SetRulesConfig(cfg rules.Config) error {
	a.cacheMu.Lock()
	defer a.cacheMu.Unlock()
	a.rulesConfig = cfg
	// Clear cache because rule config changed
	a.cache = make(map[string]*cacheEntry)
	return nil
}
