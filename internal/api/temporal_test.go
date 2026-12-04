package api

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/poltergeist-astral/poltergeist-astral/internal/result"
	"github.com/poltergeist-astral/poltergeist-astral/internal/rules"
)

func TestParseTemporalFilterEmpty(t *testing.T) {
	q := url.Values{}
	f, err := ParseTemporalFilter(q)
	if err != nil {
		t.Fatalf("ParseTemporalFilter failed: %v", err)
	}

	if f.StartTime != nil || f.EndTime != nil || f.DaysAgo != 0 {
		t.Errorf("expected empty filter, got %+v", f)
	}
}

func TestParseTemporalFilterExplicitRange(t *testing.T) {
	q := url.Values{}
	q.Set("start_time", "2026-01-01T00:00:00Z")
	q.Set("end_time", "2026-12-31T23:59:59Z")

	f, err := ParseTemporalFilter(q)
	if err != nil {
		t.Fatalf("ParseTemporalFilter failed: %v", err)
	}

	if f.StartTime == nil || f.EndTime == nil {
		t.Fatalf("expected start and end times")
	}

	if f.StartTime.Year() != 2026 || f.StartTime.Month() != time.January {
		t.Errorf("start time parsing failed")
	}

	if f.EndTime.Year() != 2026 || f.EndTime.Month() != time.December {
		t.Errorf("end time parsing failed")
	}
}

func TestParseTemporalFilterDaysAgo(t *testing.T) {
	q := url.Values{}
	q.Set("days_ago", "7")

	f, err := ParseTemporalFilter(q)
	if err != nil {
		t.Fatalf("ParseTemporalFilter failed: %v", err)
	}

	if f.DaysAgo != 7 {
		t.Errorf("expected DaysAgo=7, got %d", f.DaysAgo)
	}

	if f.StartTime == nil || f.EndTime == nil {
		t.Errorf("expected start and end times computed from days_ago")
	}

	// Verify the range is approximately 7 days
	diff := f.EndTime.Sub(*f.StartTime)
	expectedDiff := 7 * 24 * time.Hour
	if diff < expectedDiff-time.Minute || diff > expectedDiff+time.Minute {
		t.Errorf("expected diff ~7 days, got %v", diff)
	}
}

func TestParseTemporalFilterInvalidTime(t *testing.T) {
	tests := []struct {
		name    string
		param   string
		value   string
		wantErr string
	}{
		{"invalid start_time", "start_time", "not-a-date", "invalid start_time"},
		{"invalid end_time", "end_time", "2026-13-01T00:00:00Z", "invalid end_time"},
		{"start after end", "", "", "start_time cannot be after end_time"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q := url.Values{}
			if tt.name == "start after end" {
				q.Set("start_time", "2026-12-31T00:00:00Z")
				q.Set("end_time", "2026-01-01T00:00:00Z")
			} else {
				q.Set(tt.param, tt.value)
			}

			_, err := ParseTemporalFilter(q)
			if err == nil {
				t.Fatalf("expected error")
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("expected error containing %q, got %q", tt.wantErr, err.Error())
			}
		})
	}
}

func TestApplyTemporalFilter(t *testing.T) {
	now := time.Now()
	past := now.Add(-24 * time.Hour)
	future := now.Add(24 * time.Hour)

	flags := []result.Flag{
		{Timestamp: past, Rule: "rule1", Severity: rules.SeverityHigh},
		{Timestamp: now, Rule: "rule2", Severity: rules.SeverityMedium},
		{Timestamp: future, Rule: "rule3", Severity: rules.SeverityLow},
	}

	res := &result.AnalysisResult{
		Source:   result.Source{Account: "GDEMO000000000000000000000000000000000000000000000000000000", Network: "testnet"},
		Metadata: result.Metadata{},
		Flags:    flags,
		Severity: "high",
		Score:    30,
	}

	// Filter to only current and past
	filter := &TemporalFilter{
		EndTime: &now,
	}

	filtered := filter.Apply(res)

	if len(filtered.Flags) != 2 {
		t.Errorf("expected 2 flags (past + now), got %d", len(filtered.Flags))
	}

	for _, flag := range filtered.Flags {
		if flag.Timestamp.After(now) {
			t.Errorf("flag timestamp after end time should be excluded")
		}
	}
}

func TestBucketByHour(t *testing.T) {
	now := time.Now().Truncate(time.Hour).UTC()
	
	flags := []result.Flag{
		{Timestamp: now.Add(0 * time.Minute), Rule: "r1", Severity: rules.SeverityHigh},
		{Timestamp: now.Add(15 * time.Minute), Rule: "r1", Severity: rules.SeverityHigh},
		{Timestamp: now.Add(1 * time.Hour), Rule: "r2", Severity: rules.SeverityMedium},
		{Timestamp: now.Add(1*time.Hour + 30*time.Minute), Rule: "r2", Severity: rules.SeverityMedium},
		{Timestamp: now.Add(2 * time.Hour), Rule: "r3", Severity: rules.SeverityLow},
	}

	buckets := BucketByHour(flags, now, now.Add(3*time.Hour))

	if len(buckets) != 3 {
		t.Errorf("expected 3 hourly buckets, got %d", len(buckets))
	}

	if buckets[0].Count != 2 {
		t.Errorf("expected 2 flags in hour 0, got %d", buckets[0].Count)
	}

	if buckets[1].Count != 2 {
		t.Errorf("expected 2 flags in hour 1, got %d", buckets[1].Count)
	}

	if buckets[2].Count != 1 {
		t.Errorf("expected 1 flag in hour 2, got %d", buckets[2].Count)
	}
}

func TestBucketByDay(t *testing.T) {
	now := time.Now().Truncate(24 * time.Hour).UTC()

	flags := []result.Flag{
		{Timestamp: now.Add(0 * time.Hour), Rule: "r1", Severity: rules.SeverityHigh},
		{Timestamp: now.Add(12 * time.Hour), Rule: "r1", Severity: rules.SeverityHigh},
		{Timestamp: now.Add(24 * time.Hour), Rule: "r2", Severity: rules.SeverityMedium},
		{Timestamp: now.Add(48 * time.Hour), Rule: "r3", Severity: rules.SeverityLow},
	}

	buckets := BucketByDay(flags, now, now.Add(3*24*time.Hour))

	if len(buckets) != 3 {
		t.Errorf("expected 3 daily buckets, got %d", len(buckets))
	}

	if buckets[0].Count != 2 {
		t.Errorf("expected 2 flags in day 0, got %d", buckets[0].Count)
	}

	if buckets[1].Count != 1 {
		t.Errorf("expected 1 flag in day 1, got %d", buckets[1].Count)
	}

	if buckets[2].Count != 1 {
		t.Errorf("expected 1 flag in day 2, got %d", buckets[2].Count)
	}
}

func TestComputeTemporalStats(t *testing.T) {
	now := time.Now().Truncate(time.Hour).UTC()

	flags := []result.Flag{
		{Timestamp: now, Rule: "r1", Severity: rules.SeverityHigh},
		{Timestamp: now.Add(30 * time.Minute), Rule: "r1", Severity: rules.SeverityHigh},
		{Timestamp: now.Add(1 * time.Hour), Rule: "r2", Severity: rules.SeverityMedium},
		{Timestamp: now.Add(24 * time.Hour), Rule: "r3", Severity: rules.SeverityLow},
		{Timestamp: now.Add(24*time.Hour + 2*time.Hour), Rule: "r4", Severity: rules.SeverityLow},
	}

	stats := ComputeTemporalStats(flags)

	if stats.TotalFlags != 5 {
		t.Errorf("expected 5 total flags, got %d", stats.TotalFlags)
	}

	if stats.EarliestFlag.Unix() != now.Unix() {
		t.Errorf("earliest flag mismatch")
	}

	if stats.LatestFlag.Unix() != now.Add(24*time.Hour+2*time.Hour).Unix() {
		t.Errorf("latest flag mismatch")
	}

	if stats.ActiveHours != 4 {
		t.Errorf("expected 4 active hours, got %d", stats.ActiveHours)
	}

	if stats.ActiveDays != 2 {
		t.Errorf("expected 2 active days, got %d", stats.ActiveDays)
	}

	if stats.AvgPerHour < 1.0 || stats.AvgPerHour > 1.5 {
		t.Errorf("avg per hour should be ~1.25, got %f", stats.AvgPerHour)
	}

	if stats.PeakHour == nil {
		t.Errorf("peak hour should be computed")
	}

	if stats.PeakDay == nil {
		t.Errorf("peak day should be computed")
	}
}

func TestComputeTemporalStatsEmpty(t *testing.T) {
	stats := ComputeTemporalStats([]result.Flag{})

	if stats.TotalFlags != 0 {
		t.Errorf("expected 0 flags for empty input")
	}

	if stats.EarliestFlag != nil || stats.LatestFlag != nil {
		t.Errorf("expected no timestamps for empty input")
	}

	if stats.PeakHour != nil || stats.PeakDay != nil {
		t.Errorf("expected no peak buckets for empty input")
	}
}

func TestBucketWithGaps(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 1, 1, 5, 0, 0, 0, time.UTC)

	// Flags only in hours 0 and 3 (gaps in hours 1, 2, 4)
	flags := []result.Flag{
		{Timestamp: start.Add(10 * time.Minute), Rule: "r1", Severity: rules.SeverityHigh},
		{Timestamp: start.Add(3 * time.Hour), Rule: "r2", Severity: rules.SeverityMedium},
	}

	buckets := BucketByHour(flags, start, end)

	if len(buckets) != 5 {
		t.Errorf("expected 5 buckets (all hours), got %d", len(buckets))
	}

	// Verify empty buckets are still included
	if buckets[0].Count != 1 {
		t.Errorf("hour 0: expected 1 flag")
	}
	if buckets[1].Count != 0 {
		t.Errorf("hour 1: expected 0 flags (gap)")
	}
	if buckets[2].Count != 0 {
		t.Errorf("hour 2: expected 0 flags (gap)")
	}
	if buckets[3].Count != 1 {
		t.Errorf("hour 3: expected 1 flag")
	}
	if buckets[4].Count != 0 {
		t.Errorf("hour 4: expected 0 flags (gap)")
	}
}

func TestTemporalFilterNoTimeRange(t *testing.T) {
	flags := []result.Flag{
		{Timestamp: time.Now(), Rule: "r1", Severity: rules.SeverityHigh},
	}

	res := &result.AnalysisResult{
		Source:   result.Source{Account: "GDEMO000000000000000000000000000000000000000000000000000000", Network: "testnet"},
		Metadata: result.Metadata{},
		Flags:    flags,
		Severity: "high",
		Score:    30,
	}

	// No time filter
	filter := &TemporalFilter{}
	filtered := filter.Apply(res)

	if len(filtered.Flags) != 1 {
		t.Errorf("expected no filtering with empty temporal filter")
	}
}

func TestBucketByWeek(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(3 * 7 * 24 * time.Hour)

	flags := []result.Flag{
		{Timestamp: start.Add(0 * time.Hour), Rule: "r1", Severity: rules.SeverityHigh},
		{Timestamp: start.Add(8 * 24 * time.Hour), Rule: "r2", Severity: rules.SeverityMedium},
		{Timestamp: start.Add(16 * 24 * time.Hour), Rule: "r3", Severity: rules.SeverityLow},
	}

	buckets := BucketByWeek(flags, start, end)

	if len(buckets) != 3 {
		t.Errorf("expected 3 weekly buckets, got %d", len(buckets))
	}

	if buckets[0].Count != 1 {
		t.Errorf("expected 1 flag in week 0, got %d", buckets[0].Count)
	}

	if buckets[1].Count != 1 {
		t.Errorf("expected 1 flag in week 1, got %d", buckets[1].Count)
	}

	if buckets[2].Count != 1 {
		t.Errorf("expected 1 flag in week 2, got %d", buckets[2].Count)
	}
}
