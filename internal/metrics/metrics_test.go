package metrics

import (
	"strings"
	"testing"
)

// TestMetricsRecordRequest tests request recording
func TestMetricsRecordRequest(t *testing.T) {
	m := New()

	m.RecordRequest("POST", "/analyze", "200", 150.5)
	m.RecordRequest("POST", "/analyze", "200", 160.0)
	m.RecordRequest("POST", "/analyze", "422", 10.0)

	if m.RequestsTotal["/analyze"]["POST:200"] != 2 {
		t.Errorf("expected 2 successful requests, got %d", m.RequestsTotal["/analyze"]["POST:200"])
	}

	if m.RequestsTotal["/analyze"]["POST:422"] != 1 {
		t.Errorf("expected 1 error request, got %d", m.RequestsTotal["/analyze"]["POST:422"])
	}
}

// TestMetricsCacheHits tests cache metrics
func TestMetricsCacheHits(t *testing.T) {
	m := New()

	m.RecordCacheHit("/analyze")
	m.RecordCacheHit("/analyze")
	m.RecordCacheMiss("/analyze")

	if m.CacheHitsTotal["/analyze"] != 2 {
		t.Errorf("expected 2 cache hits, got %d", m.CacheHitsTotal["/analyze"])
	}

	if m.CacheMissesTotal["/analyze"] != 1 {
		t.Errorf("expected 1 cache miss, got %d", m.CacheMissesTotal["/analyze"])
	}
}

// TestMetricsHorizonCalls tests Horizon API tracking
func TestMetricsHorizonCalls(t *testing.T) {
	m := New()

	m.RecordHorizonCall(500.0)
	m.RecordHorizonCall(600.0)
	m.RecordHorizonError("timeout")
	m.RecordHorizonError("timeout")

	if m.HorizonCallsTotal != 2 {
		t.Errorf("expected 2 horizon calls, got %d", m.HorizonCallsTotal)
	}

	if m.HorizonErrorsTotal["timeout"] != 2 {
		t.Errorf("expected 2 timeout errors, got %d", m.HorizonErrorsTotal["timeout"])
	}
}

// TestMetricsFindingsDetected tests finding detection tracking
func TestMetricsFindingsDetected(t *testing.T) {
	m := New()

	m.RecordFindingDetected("dusting")
	m.RecordFindingDetected("dusting")
	m.RecordFindingDetected("payment_burst")
	m.RecordAccountAnalyzed()
	m.RecordAccountAnalyzed()

	if m.FindingsDetectedTotal["dusting"] != 2 {
		t.Errorf("expected 2 dusting findings, got %d", m.FindingsDetectedTotal["dusting"])
	}

	if m.FindingsDetectedTotal["payment_burst"] != 1 {
		t.Errorf("expected 1 payment_burst finding, got %d", m.FindingsDetectedTotal["payment_burst"])
	}

	if m.AccountsAnalyzedTotal != 2 {
		t.Errorf("expected 2 accounts analyzed, got %d", m.AccountsAnalyzedTotal)
	}
}

// TestMetricsErrors tests error tracking
func TestMetricsErrors(t *testing.T) {
	m := New()

	m.RecordError("validation_error")
	m.RecordError("validation_error")
	m.RecordError("network_error")

	if m.ErrorsTotal["validation_error"] != 2 {
		t.Errorf("expected 2 validation errors, got %d", m.ErrorsTotal["validation_error"])
	}

	if m.ErrorsTotal["network_error"] != 1 {
		t.Errorf("expected 1 network error, got %d", m.ErrorsTotal["network_error"])
	}
}

// TestMetricsInFlightRequests tests in-flight tracking
func TestMetricsInFlightRequests(t *testing.T) {
	m := New()

	m.IncrementRequestsInFlight()
	m.IncrementRequestsInFlight()
	m.IncrementRequestsInFlight()

	if m.RequestsInFlight != 3 {
		t.Errorf("expected 3 in-flight, got %d", m.RequestsInFlight)
	}

	m.DecrementRequestsInFlight()
	m.DecrementRequestsInFlight()

	if m.RequestsInFlight != 1 {
		t.Errorf("expected 1 in-flight, got %d", m.RequestsInFlight)
	}
}

// TestPrometheusMetrics tests Prometheus format output
func TestPrometheusMetrics(t *testing.T) {
	m := New()

	m.RecordRequest("POST", "/analyze", "200", 150.0)
	m.RecordCacheHit("/analyze")
	m.RecordHorizonCall(500.0)
	m.RecordFindingDetected("dusting")
	m.RecordAccountAnalyzed()

	output := m.GetPrometheusMetrics()

	// Verify output contains expected metrics
	if !strings.Contains(output, "astral_requests_total") {
		t.Error("missing requests_total metric")
	}

	if !strings.Contains(output, "astral_cache_hits_total") {
		t.Error("missing cache_hits_total metric")
	}

	if !strings.Contains(output, "astral_horizon_calls_total") {
		t.Error("missing horizon_calls_total metric")
	}

	if !strings.Contains(output, "astral_findings_detected_total") {
		t.Error("missing findings_detected_total metric")
	}

	if !strings.Contains(output, "astral_accounts_analyzed_total") {
		t.Error("missing accounts_analyzed_total metric")
	}

	// Verify format
	if !strings.Contains(output, "# HELP") {
		t.Error("missing HELP lines in Prometheus output")
	}

	if !strings.Contains(output, "# TYPE") {
		t.Error("missing TYPE lines in Prometheus output")
	}
}

// TestGetStats tests stats retrieval
func TestGetStats(t *testing.T) {
	m := New()

	m.RecordAccountAnalyzed()
	m.RecordAccountAnalyzed()
	m.RecordCacheHit("/analyze")
	m.RecordCacheHit("/analyze")
	m.RecordCacheMiss("/analyze")

	stats := m.GetStats()

	if stats["accounts_analyzed"] != int64(2) {
		t.Errorf("expected 2 accounts, got %v", stats["accounts_analyzed"])
	}

	if stats["cache_hit_rate"].(float64) < 0.6 || stats["cache_hit_rate"].(float64) > 0.7 {
		t.Errorf("expected ~0.67 cache hit rate, got %v", stats["cache_hit_rate"])
	}
}

// TestClearMetrics tests metrics clearing
func TestClearMetrics(t *testing.T) {
	m := New()

	m.RecordRequest("POST", "/analyze", "200", 150.0)
	m.RecordAccountAnalyzed()
	m.RecordCacheHit("/analyze")

	m.ClearMetrics()

	if m.AccountsAnalyzedTotal != 0 {
		t.Error("accounts should be cleared")
	}

	if len(m.RequestsTotal) != 0 {
		t.Error("requests should be cleared")
	}

	if len(m.CacheHitsTotal) != 0 {
		t.Error("cache hits should be cleared")
	}
}

// TestMetricsThreadSafety tests concurrent access
func TestMetricsThreadSafety(t *testing.T) {
	m := New()

	// Simulate concurrent access
	done := make(chan bool)

	for i := 0; i < 10; i++ {
		go func() {
			m.RecordRequest("POST", "/analyze", "200", 100.0)
			m.RecordCacheHit("/analyze")
			m.RecordFindingDetected("dusting")
			m.RecordAccountAnalyzed()
			done <- true
		}()
	}

	for i := 0; i < 10; i++ {
		<-done
	}

	if m.AccountsAnalyzedTotal != 10 {
		t.Errorf("expected 10 accounts, got %d", m.AccountsAnalyzedTotal)
	}

	if m.FindingsDetectedTotal["dusting"] != 10 {
		t.Errorf("expected 10 findings, got %d", m.FindingsDetectedTotal["dusting"])
	}
}

// TestPercentileCalculation tests percentile function
func TestPercentileCalculation(t *testing.T) {
	values := []float64{10, 20, 30, 40, 50, 60, 70, 80, 90, 100}

	p50 := percentile(values, 50)
	if p50 < 40 || p50 > 60 {
		t.Errorf("p50 should be around 50, got %f", p50)
	}

	p95 := percentile(values, 95)
	if p95 < 85 || p95 > 100 {
		t.Errorf("p95 should be around 95, got %f", p95)
	}
}

// BenchmarkMetrics benchmarks metric recording
func BenchmarkMetrics(b *testing.B) {
	m := New()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.RecordRequest("POST", "/analyze", "200", 150.0)
		m.RecordCacheHit("/analyze")
		m.RecordFindingDetected("dusting")
		m.RecordAccountAnalyzed()
	}
}
