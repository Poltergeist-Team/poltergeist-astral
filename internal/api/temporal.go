package api

import (
	"fmt"
	"net/url"
	"time"

	"github.com/poltergeist-astral/poltergeist-astral/internal/result"
	"github.com/poltergeist-astral/poltergeist-astral/internal/rules"
)

// TemporalFilter represents time-based filtering parameters.
type TemporalFilter struct {
	StartTime *time.Time // Filter events after this time (inclusive)
	EndTime   *time.Time // Filter events before this time (exclusive)
	DaysAgo   int        // Filter events from last N days (alternative to explicit times)
}

// ParseTemporalFilter extracts temporal parameters from query string.
// Supports:
// - start_time and end_time (RFC3339 format)
// - days_ago (last N days from now)
func ParseTemporalFilter(q url.Values) (*TemporalFilter, error) {
	f := &TemporalFilter{}

	// Parse explicit time range
	if startStr := q.Get("start_time"); startStr != "" {
		t, err := time.Parse(time.RFC3339, startStr)
		if err != nil {
			return nil, fmt.Errorf("invalid start_time (use RFC3339 format like 2026-01-01T00:00:00Z): %w", err)
		}
		f.StartTime = &t
	}

	if endStr := q.Get("end_time"); endStr != "" {
		t, err := time.Parse(time.RFC3339, endStr)
		if err != nil {
			return nil, fmt.Errorf("invalid end_time (use RFC3339 format like 2026-12-31T23:59:59Z): %w", err)
		}
		f.EndTime = &t
	}

	// Parse relative time (days_ago)
	if daysStr := q.Get("days_ago"); daysStr != "" {
		days, err := parsePositiveInt(daysStr)
		if err != nil {
			return nil, fmt.Errorf("invalid days_ago: %w", err)
		}
		f.DaysAgo = days

		// If days_ago is specified, ignore start_time and set time range
		if f.DaysAgo > 0 {
			now := time.Now()
			startTime := now.AddDate(0, 0, -f.DaysAgo).UTC()
			f.StartTime = &startTime
			f.EndTime = &now
		}
	}

	// Validate time range
	if f.StartTime != nil && f.EndTime != nil && f.StartTime.After(*f.EndTime) {
		return nil, fmt.Errorf("start_time cannot be after end_time")
	}

	return f, nil
}

// ApplyTemporal filters analysis results by timestamp.
// Returns flags that occur within the temporal range.
func (f *TemporalFilter) Apply(res *result.AnalysisResult) *result.AnalysisResult {
	if res == nil || (f.StartTime == nil && f.EndTime == nil) {
		return res
	}

	filtered := *res
	filtered.Flags = filterFlagsByTime(res.Flags, f.StartTime, f.EndTime)
	
	// Recalculate severity and score based on filtered flags
	filtered.Severity = calculateOverallSeverity(filtered.Flags)
	filtered.Score = calculateFilteredScore(filtered.Flags)

	return &filtered
}

// filterFlagsByTime returns matches that fall within the time range.
func filterFlagsByTime(flags []rules.Match, startTime, endTime *time.Time) []rules.Match {
	if startTime == nil && endTime == nil {
		return flags
	}

	var filtered []rules.Match
	for _, flag := range flags {
		// Flag.Timestamp in range: [startTime, endTime)
		if startTime != nil && flag.Timestamp.Before(*startTime) {
			continue
		}
		if endTime != nil && flag.Timestamp.After(*endTime) || flag.Timestamp.Equal(*endTime) {
			continue
		}
		filtered = append(filtered, flag)
	}

	return filtered
}

// TemporalBucket groups flags by time period.
type TemporalBucket struct {
	StartTime time.Time   `json:"start_time"`
	EndTime   time.Time   `json:"end_time"`
	Count     int         `json:"count"`
	Flags     []rules.Match `json:"flags"`
}

// BucketByHour groups flags into hourly buckets.
func BucketByHour(flags []rules.Match, startTime, endTime time.Time) []TemporalBucket {
	return bucketFlags(flags, startTime, endTime, 1*time.Hour)
}

// BucketByDay groups flags into daily buckets.
func BucketByDay(flags []result.Flag, startTime, endTime time.Time) []TemporalBucket {
	return bucketFlags(flags, startTime, endTime, 24*time.Hour)
}

// BucketByWeek groups flags into weekly buckets.
func BucketByWeek(flags []result.Flag, startTime, endTime time.Time) []TemporalBucket {
	return bucketFlags(flags, startTime, endTime, 7*24*time.Hour)
}

// bucketFlags groups flags into buckets of the specified duration.
func bucketFlags(flags []result.Flag, startTime, endTime time.Time, duration time.Duration) []TemporalBucket {
	if startTime.After(endTime) {
		return []TemporalBucket{}
	}

	// Create bucket map
	buckets := make(map[int64][]result.Flag)
	bucketStarts := make(map[int64]time.Time)

	for _, flag := range flags {
		// Skip flags outside time range
		if flag.Timestamp.Before(startTime) || !flag.Timestamp.Before(endTime) {
			continue
		}

		// Calculate which bucket this flag belongs to
		bucketsFromStart := flag.Timestamp.Sub(startTime) / duration
		bucketKey := int64(bucketsFromStart)
		bucketStart := startTime.Add(time.Duration(bucketKey) * duration)

		buckets[bucketKey] = append(buckets[bucketKey], flag)
		bucketStarts[bucketKey] = bucketStart
	}

	// Convert to sorted list
	var result []TemporalBucket
	for bucketKey := int64(0); ; bucketKey++ {
		bucketStart := startTime.Add(time.Duration(bucketKey) * duration)
		bucketEnd := bucketStart.Add(duration)

		if bucketStart.After(endTime) || bucketStart.Equal(endTime) {
			break
		}

		// Cap bucket end at overall end time
		if bucketEnd.After(endTime) {
			bucketEnd = endTime
		}

		flags := buckets[bucketKey]
		result = append(result, TemporalBucket{
			StartTime: bucketStart,
			EndTime:   bucketEnd,
			Count:     len(flags),
			Flags:     flags,
		})
	}

	return result
}

// TemporalStats computes statistics about flag distribution over time.
type TemporalStats struct {
	EarliestFlag  *time.Time `json:"earliest_flag,omitempty"`
	LatestFlag    *time.Time `json:"latest_flag,omitempty"`
	TotalFlags    int        `json:"total_flags"`
	ActiveHours   int        `json:"active_hours"`
	ActiveDays    int        `json:"active_days"`
	AvgPerHour    float64    `json:"avg_per_hour"`
	AvgPerDay     float64    `json:"avg_per_day"`
	PeakHour      *TemporalBucket `json:"peak_hour,omitempty"`
	PeakDay       *TemporalBucket `json:"peak_day,omitempty"`
}

// ComputeTemporalStats computes statistics about flag distribution.
func ComputeTemporalStats(flags []result.Flag) *TemporalStats {
	if len(flags) == 0 {
		return &TemporalStats{TotalFlags: 0}
	}

	// Find time range
	earliest := flags[0].Timestamp
	latest := flags[0].Timestamp
	for _, f := range flags {
		if f.Timestamp.Before(earliest) {
			earliest = f.Timestamp
		}
		if f.Timestamp.After(latest) {
			latest = f.Timestamp
		}
	}

	// Calculate stats
	stats := &TemporalStats{
		EarliestFlag: &earliest,
		LatestFlag:   &latest,
		TotalFlags:   len(flags),
	}

	// Count active hours and days
	activeHours := make(map[string]bool)
	activeDays := make(map[string]bool)
	for _, f := range flags {
		activeHours[f.Timestamp.Format("2006-01-02 15:00")] = true
		activeDays[f.Timestamp.Format("2006-01-02")] = true
	}
	stats.ActiveHours = len(activeHours)
	stats.ActiveDays = len(activeDays)

	// Compute averages
	if stats.ActiveHours > 0 {
		stats.AvgPerHour = float64(stats.TotalFlags) / float64(stats.ActiveHours)
	}
	if stats.ActiveDays > 0 {
		stats.AvgPerDay = float64(stats.TotalFlags) / float64(stats.ActiveDays)
	}

	// Find peak hour and day
	hourBuckets := BucketByHour(flags, earliest, latest.Add(1*time.Second))
	for _, bucket := range hourBuckets {
		if stats.PeakHour == nil || bucket.Count > stats.PeakHour.Count {
			b := bucket
			stats.PeakHour = &b
		}
	}

	dayBuckets := BucketByDay(flags, earliest, latest.Add(24*time.Hour))
	for _, bucket := range dayBuckets {
		if stats.PeakDay == nil || bucket.Count > stats.PeakDay.Count {
			b := bucket
			stats.PeakDay = &b
		}
	}

	return stats
}

// parsePositiveInt safely parses a positive integer from string.
func parsePositiveInt(s string) (int, error) {
	var n int
	_, err := fmt.Sscanf(s, "%d", &n)
	if err != nil {
		return 0, fmt.Errorf("invalid integer: %w", err)
	}
	if n < 0 {
		return 0, fmt.Errorf("must be non-negative, got %d", n)
	}
	return n, nil
}
