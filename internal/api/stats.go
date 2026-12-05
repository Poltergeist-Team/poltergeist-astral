package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/poltergeist-astral/poltergeist-astral/internal/horizon"
	"github.com/poltergeist-astral/poltergeist-astral/internal/result"
	"github.com/poltergeist-astral/poltergeist-astral/internal/rules"
)

// AccountStats holds summary statistics about an account's activity.
type AccountStats struct {
	Account              string            `json:"account"`
	Network              string            `json:"network"`
	ScannedOperations    int               `json:"scanned_operations"`
	TruncatedAt          bool              `json:"truncated_at"`
	LastScannedTime      time.Time         `json:"last_scanned_time"`
	FlagsCount           int               `json:"flags_count"`
	FlagsBySeverity      map[string]int    `json:"flags_by_severity"`
	FlagsByRule          map[string]int    `json:"flags_by_rule"`
	HighestRiskScore     int               `json:"highest_risk_score"`
	AverageRiskScore     float64           `json:"average_risk_score"`
	OverallRisk          string            `json:"overall_risk"`
	TimeRange            TimeRangeInfo     `json:"time_range"`
	ActivityMetrics      ActivityMetrics   `json:"activity_metrics"`
}

// TimeRangeInfo describes the time range of scanned operations.
type TimeRangeInfo struct {
	From     time.Time `json:"from,omitempty"`
	To       time.Time `json:"to,omitempty"`
	DaysSpan int       `json:"days_span"`
}

// ActivityMetrics describes the account's activity patterns.
type ActivityMetrics struct {
	TotalFlags       int     `json:"total_flags"`
	ActiveHours      int     `json:"active_hours"`
	ActiveDays       int     `json:"active_days"`
	PeakActivityHour string  `json:"peak_activity_hour,omitempty"`
	AvgFlagsPerDay   float64 `json:"avg_flags_per_day"`
	AvgFlagsPerHour  float64 `json:"avg_flags_per_hour"`
}

// ComputeAccountStats computes statistics from an AnalysisResult.
func ComputeAccountStats(res *result.AnalysisResult) *AccountStats {
	if res == nil {
		return nil
	}

	stats := &AccountStats{
		Account:           res.Source.Account,
		Network:           res.Source.Network,
		ScannedOperations: res.Metadata.ScannedOperations,
		TruncatedAt:       res.Metadata.TruncatedAt,
		LastScannedTime:   res.Metadata.AnalyzedAt,
		FlagsCount:        len(res.Flags),
		FlagsBySeverity:   make(map[string]int),
		FlagsByRule:       make(map[string]int),
		HighestRiskScore:  res.Score,
		AverageRiskScore:  0,
		OverallRisk:       res.Severity,
	}

	// Count by severity and rule
	for _, flag := range res.Flags {
		severity := string(flag.Severity)
		stats.FlagsBySeverity[severity]++
		stats.FlagsByRule[flag.Rule]++
	}

	// Calculate average risk score
	if len(res.Flags) > 0 {
		stats.AverageRiskScore = float64(res.Score) / float64(len(res.Flags))
	}

	// Compute time range
	if len(res.Flags) > 0 {
		earliest := res.Flags[0].Timestamp
		latest := res.Flags[0].Timestamp

		for _, flag := range res.Flags {
			if flag.Timestamp.Before(earliest) {
				earliest = flag.Timestamp
			}
			if flag.Timestamp.After(latest) {
				latest = flag.Timestamp
			}
		}

		stats.TimeRange = TimeRangeInfo{
			From:     earliest,
			To:       latest,
			DaysSpan: int(latest.Sub(earliest).Hours() / 24),
		}

		// Compute activity metrics
		stats.ActivityMetrics = computeActivityMetrics(res.Flags)
	}

	return stats
}

// computeActivityMetrics calculates activity patterns.
func computeActivityMetrics(flags []rules.Match) ActivityMetrics {
	if len(flags) == 0 {
		return ActivityMetrics{}
	}

	activeHours := make(map[string]bool)
	activeDays := make(map[string]bool)
	hourCounts := make(map[string]int)

	for _, f := range flags {
		hourKey := f.Timestamp.Format("2006-01-02 15:00")
		dayKey := f.Timestamp.Format("2006-01-02")

		activeHours[hourKey] = true
		activeDays[dayKey] = true
		hourCounts[hourKey]++
	}

	metrics := ActivityMetrics{
		TotalFlags:  len(flags),
		ActiveHours: len(activeHours),
		ActiveDays:  len(activeDays),
	}

	// Find peak activity hour
	var maxCount int
	for hour, count := range hourCounts {
		if count > maxCount {
			maxCount = count
			metrics.PeakActivityHour = hour
		}
	}

	// Calculate averages
	if metrics.ActiveDays > 0 {
		metrics.AvgFlagsPerDay = float64(metrics.TotalFlags) / float64(metrics.ActiveDays)
	}
	if metrics.ActiveHours > 0 {
		metrics.AvgFlagsPerHour = float64(metrics.TotalFlags) / float64(metrics.ActiveHours)
	}

	return metrics
}

// handleStats handles GET /stats/{account} requests.
func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// Extract account from path
	account := r.PathValue("account")
	if account == "" {
		s.writeError(w, http.StatusBadRequest, "Account address required")
		return
	}

	// Get network from query param (default testnet)
	network := r.URL.Query().Get("network")
	if network == "" {
		network = "testnet"
	}

	if network != "testnet" && network != "mainnet" {
		s.writeError(w, http.StatusBadRequest, "Network must be 'testnet' or 'mainnet'")
		return
	}

	// Check mainnet
	if network == "mainnet" && !s.cfg.AllowMainnet {
		s.writeError(w, http.StatusUnprocessableEntity, "Mainnet is not enabled on this server")
		return
	}

	// Analyze the account
	ctx, cancel := context.WithTimeout(r.Context(), s.cfg.HTTPTimeout)
	defer cancel()

	res, err := s.analyzer.Analyze(ctx, network, account, s.cfg.MaxOperationsLimit)
	if err != nil {
		if herr, ok := err.(*horizon.HorizonError); ok {
			switch herr.Type {
			case horizon.ErrTypeNotFound:
				s.writeError(w, http.StatusNotFound, "Account not found")
				return
			case horizon.ErrTypeRateLimited:
				s.writeError(w, http.StatusTooManyRequests, "Horizon rate limited")
				return
			}
		}
		s.writeError(w, http.StatusInternalServerError, "Failed to fetch account data")
		return
	}

	// Compute stats
	stats := ComputeAccountStats(res)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(stats); err != nil {
		s.logger.Error("error encoding stats response", "error", err)
	}
}
