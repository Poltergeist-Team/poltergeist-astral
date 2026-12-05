// Package metrics provides application-level metrics collection for analysis operations.
package metrics

import (
	"fmt"
	"sync"
	"time"
)

// Metrics holds all Prometheus-style metrics
type Metrics struct {
	mu sync.RWMutex

	// Request metrics
	RequestsTotal    map[string]map[string]int64 // {method}{status} -> count
	RequestsDuration map[string][]float64        // {endpoint} -> durations in ms
	RequestsInFlight int64

	// Cache metrics
	CacheHitsTotal   map[string]int64 // {endpoint} -> count
	CacheMissesTotal map[string]int64 // {endpoint} -> count

	// Horizon metrics
	HorizonCallsTotal  int64
	HorizonErrorsTotal map[string]int64 // {reason} -> count
	HorizonDurationMs  []float64

	// Rule detection metrics
	FindingsDetectedTotal map[string]int64 // {rule} -> count
	AccountsAnalyzedTotal int64

	// Error metrics
	ErrorsTotal map[string]int64 // {error_type} -> count
}

// New creates a new Metrics instance
func New() *Metrics {
	return &Metrics{
		RequestsTotal:         make(map[string]map[string]int64),
		RequestsDuration:      make(map[string][]float64),
		CacheHitsTotal:        make(map[string]int64),
		CacheMissesTotal:      make(map[string]int64),
		HorizonErrorsTotal:    make(map[string]int64),
		FindingsDetectedTotal: make(map[string]int64),
		ErrorsTotal:           make(map[string]int64),
	}
}

// RecordRequest records an HTTP request
func (m *Metrics) RecordRequest(method, endpoint, status string, durationMs float64) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Track request count by method and status
	key := fmt.Sprintf("%s:%s", method, status)
	if _, exists := m.RequestsTotal[endpoint]; !exists {
		m.RequestsTotal[endpoint] = make(map[string]int64)
	}
	m.RequestsTotal[endpoint][key]++

	// Track duration
	m.RequestsDuration[endpoint] = append(m.RequestsDuration[endpoint], durationMs)
}

// RecordCacheHit records a cache hit
func (m *Metrics) RecordCacheHit(endpoint string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.CacheHitsTotal[endpoint]++
}

// RecordCacheMiss records a cache miss
func (m *Metrics) RecordCacheMiss(endpoint string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.CacheMissesTotal[endpoint]++
}

// RecordHorizonCall records a Horizon API call
func (m *Metrics) RecordHorizonCall(durationMs float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.HorizonCallsTotal++
	m.HorizonDurationMs = append(m.HorizonDurationMs, durationMs)
}

// RecordHorizonError records a Horizon API error
func (m *Metrics) RecordHorizonError(reason string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.HorizonErrorsTotal[reason]++
}

// RecordFindingDetected records a finding from a detection rule
func (m *Metrics) RecordFindingDetected(ruleName string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.FindingsDetectedTotal[ruleName]++
}

// RecordAccountAnalyzed increments the total accounts analyzed
func (m *Metrics) RecordAccountAnalyzed() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.AccountsAnalyzedTotal++
}

// RecordError records an error occurrence
func (m *Metrics) RecordError(errorType string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ErrorsTotal[errorType]++
}

// IncrementRequestsInFlight increments the in-flight request counter
func (m *Metrics) IncrementRequestsInFlight() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.RequestsInFlight++
}

// DecrementRequestsInFlight decrements the in-flight request counter
func (m *Metrics) DecrementRequestsInFlight() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.RequestsInFlight--
}

// GetPrometheusMetrics returns metrics in Prometheus format
func (m *Metrics) GetPrometheusMetrics() string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var output string

	// HELP and TYPE lines
	output += "# HELP astral_requests_total Total HTTP requests\n"
	output += "# TYPE astral_requests_total counter\n"

	// Request metrics
	for endpoint, statuses := range m.RequestsTotal {
		for key, count := range statuses {
			parts := make([]string, 0)
			// Parse key like "POST:200"
			method := "UNKNOWN"
			status := "UNKNOWN"
			_, _ = fmt.Sscanf(key, "%s:%s", &method, &status)
			parts = append(parts, fmt.Sprintf(`method="%s"`, method))
			parts = append(parts, fmt.Sprintf(`endpoint="%s"`, endpoint))
			parts = append(parts, fmt.Sprintf(`status="%s"`, status))
			output += fmt.Sprintf("astral_requests_total{%s} %d\n", joinLabels(parts), count)
		}
	}

	// Request duration percentiles
	output += "\n# HELP astral_request_duration_ms HTTP request duration in milliseconds\n"
	output += "# TYPE astral_request_duration_ms histogram\n"
	for endpoint, durations := range m.RequestsDuration {
		if len(durations) == 0 {
			continue
		}

		p50 := percentile(durations, 50)
		p95 := percentile(durations, 95)
		p99 := percentile(durations, 99)

		output += fmt.Sprintf(`astral_request_duration_ms{endpoint="%s",percentile="50"} %f`+"\n", endpoint, p50)
		output += fmt.Sprintf(`astral_request_duration_ms{endpoint="%s",percentile="95"} %f`+"\n", endpoint, p95)
		output += fmt.Sprintf(`astral_request_duration_ms{endpoint="%s",percentile="99"} %f`+"\n", endpoint, p99)
	}

	// Cache metrics
	output += "\n# HELP astral_cache_hits_total Total cache hits\n"
	output += "# TYPE astral_cache_hits_total counter\n"
	for endpoint, count := range m.CacheHitsTotal {
		output += fmt.Sprintf(`astral_cache_hits_total{endpoint="%s"} %d`+"\n", endpoint, count)
	}

	output += "\n# HELP astral_cache_misses_total Total cache misses\n"
	output += "# TYPE astral_cache_misses_total counter\n"
	for endpoint, count := range m.CacheMissesTotal {
		output += fmt.Sprintf(`astral_cache_misses_total{endpoint="%s"} %d`+"\n", endpoint, count)
	}

	// Horizon metrics
	output += "\n# HELP astral_horizon_calls_total Total calls to Horizon API\n"
	output += "# TYPE astral_horizon_calls_total counter\n"
	output += fmt.Sprintf("astral_horizon_calls_total %d\n", m.HorizonCallsTotal)

	output += "\n# HELP astral_horizon_errors_total Total Horizon API errors\n"
	output += "# TYPE astral_horizon_errors_total counter\n"
	for reason, count := range m.HorizonErrorsTotal {
		output += fmt.Sprintf(`astral_horizon_errors_total{reason="%s"} %d`+"\n", reason, count)
	}

	output += "\n# HELP astral_horizon_duration_ms Horizon API call duration\n"
	output += "# TYPE astral_horizon_duration_ms histogram\n"
	if len(m.HorizonDurationMs) > 0 {
		p50 := percentile(m.HorizonDurationMs, 50)
		p95 := percentile(m.HorizonDurationMs, 95)
		p99 := percentile(m.HorizonDurationMs, 99)
		output += fmt.Sprintf(`astral_horizon_duration_ms{percentile="50"} %f`+"\n", p50)
		output += fmt.Sprintf(`astral_horizon_duration_ms{percentile="95"} %f`+"\n", p95)
		output += fmt.Sprintf(`astral_horizon_duration_ms{percentile="99"} %f`+"\n", p99)
	}

	// Rule detection metrics
	output += "\n# HELP astral_findings_detected_total Total findings detected by rule\n"
	output += "# TYPE astral_findings_detected_total counter\n"
	for rule, count := range m.FindingsDetectedTotal {
		output += fmt.Sprintf(`astral_findings_detected_total{rule="%s"} %d`+"\n", rule, count)
	}

	// Account analysis metrics
	output += "\n# HELP astral_accounts_analyzed_total Total accounts analyzed\n"
	output += "# TYPE astral_accounts_analyzed_total counter\n"
	output += fmt.Sprintf("astral_accounts_analyzed_total %d\n", m.AccountsAnalyzedTotal)

	// Error metrics
	output += "\n# HELP astral_errors_total Total errors by type\n"
	output += "# TYPE astral_errors_total counter\n"
	for errType, count := range m.ErrorsTotal {
		output += fmt.Sprintf(`astral_errors_total{type="%s"} %d`+"\n", errType, count)
	}

	// In-flight requests
	output += "\n# HELP astral_requests_in_flight Current in-flight requests\n"
	output += "# TYPE astral_requests_in_flight gauge\n"
	output += fmt.Sprintf("astral_requests_in_flight %d\n", m.RequestsInFlight)

	return output
}

// Helper functions

func joinLabels(labels []string) string {
	result := ""
	for i, label := range labels {
		if i > 0 {
			result += ","
		}
		result += label
	}
	return result
}

func percentile(values []float64, p int) float64 {
	if len(values) == 0 {
		return 0
	}

	if len(values) == 1 {
		return values[0]
	}

	// Simple percentile calculation (not perfect but good enough)
	sorted := make([]float64, len(values))
	copy(sorted, values)

	// Bubble sort for simplicity (fine for metrics)
	for i := 0; i < len(sorted); i++ {
		for j := i + 1; j < len(sorted); j++ {
			if sorted[j] < sorted[i] {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}

	index := (len(sorted) * p) / 100
	if index >= len(sorted) {
		index = len(sorted) - 1
	}

	return sorted[index]
}

// ClearMetrics resets all metrics (useful for testing)
func (m *Metrics) ClearMetrics() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.RequestsTotal = make(map[string]map[string]int64)
	m.RequestsDuration = make(map[string][]float64)
	m.CacheHitsTotal = make(map[string]int64)
	m.CacheMissesTotal = make(map[string]int64)
	m.HorizonErrorsTotal = make(map[string]int64)
	m.FindingsDetectedTotal = make(map[string]int64)
	m.ErrorsTotal = make(map[string]int64)
	m.RequestsInFlight = 0
	m.HorizonCallsTotal = 0
	m.AccountsAnalyzedTotal = 0
	m.HorizonDurationMs = nil
}

// GetStats returns simple statistics for monitoring
func (m *Metrics) GetStats() map[string]interface{} {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return map[string]interface{}{
		"accounts_analyzed":  m.AccountsAnalyzedTotal,
		"requests_total":     countTotal(m.RequestsTotal),
		"cache_hit_rate":     cacheHitRate(m.CacheHitsTotal, m.CacheMissesTotal),
		"horizon_calls":      m.HorizonCallsTotal,
		"horizon_errors":     countTotal(toMap(m.HorizonErrorsTotal)),
		"requests_in_flight": m.RequestsInFlight,
		"total_errors":       countTotal(toMap(m.ErrorsTotal)),
		"timestamp":          time.Now().UTC(),
	}
}

// Helper functions for stats

func countTotal(m map[string]map[string]int64) int64 {
	var total int64
	for _, inner := range m {
		for _, count := range inner {
			total += count
		}
	}
	return total
}

func cacheHitRate(hits, misses map[string]int64) float64 {
	var totalHits, totalMisses int64
	for _, h := range hits {
		totalHits += h
	}
	for _, m := range misses {
		totalMisses += m
	}

	if totalHits+totalMisses == 0 {
		return 0
	}

	return float64(totalHits) / float64(totalHits+totalMisses)
}

func toMap(m map[string]int64) map[string]map[string]int64 {
	result := make(map[string]map[string]int64)
	for k, v := range m {
		result[k] = map[string]int64{k: v}
	}
	return result
}
