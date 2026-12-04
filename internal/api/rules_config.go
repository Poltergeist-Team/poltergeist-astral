package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/poltergeist-astral/poltergeist-astral/internal/rules"
)

// RuleConfigRequest represents a request to update rule configuration.
type RuleConfigRequest struct {
	// Payment burst thresholds
	PaymentBurstCount  *int    `json:"payment_burst_count,omitempty"`
	PaymentBurstMinutes *int    `json:"payment_burst_minutes,omitempty"` // Convert to duration
	
	// Dusting thresholds
	DustingAmount     *float64 `json:"dusting_amount,omitempty"`
	DustingRecipients *int     `json:"dusting_recipients,omitempty"`
	DustingHours      *int     `json:"dusting_hours,omitempty"` // Convert to duration
	
	// Account fanout thresholds
	AccountFanoutCount  *int `json:"account_fanout_count,omitempty"`
	AccountFanoutHours  *int `json:"account_fanout_hours,omitempty"` // Convert to duration
	
	// Round trip thresholds
	RoundTripCount *int `json:"round_trip_count,omitempty"`
	RoundTripHours *int `json:"round_trip_hours,omitempty"` // Convert to duration
	
	// Large transfer thresholds
	LargeTransferMultiple *float64 `json:"large_transfer_multiple,omitempty"`
	LargeTransferMinimum  *float64 `json:"large_transfer_minimum,omitempty"`
	LargeTransferMinOps   *int     `json:"large_transfer_min_ops,omitempty"`
}

// RuleConfigResponse represents the current rule configuration.
type RuleConfigResponse struct {
	PaymentBurstCount     int     `json:"payment_burst_count"`
	PaymentBurstMinutes   int     `json:"payment_burst_minutes"`
	DustingAmount         float64 `json:"dusting_amount"`
	DustingRecipients     int     `json:"dusting_recipients"`
	DustingHours          int     `json:"dusting_hours"`
	AccountFanoutCount    int     `json:"account_fanout_count"`
	AccountFanoutHours    int     `json:"account_fanout_hours"`
	RoundTripCount        int     `json:"round_trip_count"`
	RoundTripHours        int     `json:"round_trip_hours"`
	LargeTransferMultiple float64 `json:"large_transfer_multiple"`
	LargeTransferMinimum  float64 `json:"large_transfer_minimum"`
	LargeTransferMinOps   int     `json:"large_transfer_min_ops"`
}

// configFromRequest converts a request to a rules.Config, applying only specified updates.
func (s *Server) configFromRequest(req RuleConfigRequest, current rules.Config) rules.Config {
	cfg := current
	
	if req.PaymentBurstCount != nil {
		cfg.PaymentBurstCount = *req.PaymentBurstCount
	}
	if req.PaymentBurstMinutes != nil {
		cfg.PaymentBurstWindow = time.Duration(*req.PaymentBurstMinutes) * time.Minute
	}
	
	if req.DustingAmount != nil {
		cfg.DustingAmount = *req.DustingAmount
	}
	if req.DustingRecipients != nil {
		cfg.DustingRecipients = *req.DustingRecipients
	}
	if req.DustingHours != nil {
		cfg.DustingWindow = time.Duration(*req.DustingHours) * time.Hour
	}
	
	if req.AccountFanoutCount != nil {
		cfg.AccountFanoutCount = *req.AccountFanoutCount
	}
	if req.AccountFanoutHours != nil {
		cfg.AccountFanoutWindow = time.Duration(*req.AccountFanoutHours) * time.Hour
	}
	
	if req.RoundTripCount != nil {
		cfg.RoundTripCount = *req.RoundTripCount
	}
	if req.RoundTripHours != nil {
		cfg.RoundTripWindow = time.Duration(*req.RoundTripHours) * time.Hour
	}
	
	if req.LargeTransferMultiple != nil {
		cfg.LargeTransferMultiple = *req.LargeTransferMultiple
	}
	if req.LargeTransferMinimum != nil {
		cfg.LargeTransferMinimum = *req.LargeTransferMinimum
	}
	if req.LargeTransferMinOps != nil {
		cfg.LargeTransferMinOps = *req.LargeTransferMinOps
	}
	
	return cfg
}

// responseFromConfig converts a rules.Config to a response.
func responseFromConfig(cfg rules.Config) RuleConfigResponse {
	return RuleConfigResponse{
		PaymentBurstCount:     cfg.PaymentBurstCount,
		PaymentBurstMinutes:   int(cfg.PaymentBurstWindow.Minutes()),
		DustingAmount:         cfg.DustingAmount,
		DustingRecipients:     cfg.DustingRecipients,
		DustingHours:          int(cfg.DustingWindow.Hours()),
		AccountFanoutCount:    cfg.AccountFanoutCount,
		AccountFanoutHours:    int(cfg.AccountFanoutWindow.Hours()),
		RoundTripCount:        cfg.RoundTripCount,
		RoundTripHours:        int(cfg.RoundTripWindow.Hours()),
		LargeTransferMultiple: cfg.LargeTransferMultiple,
		LargeTransferMinimum:  cfg.LargeTransferMinimum,
		LargeTransferMinOps:   cfg.LargeTransferMinOps,
	}
}

// handleRulesConfig handles GET and PUT requests to /rules/config.
// GET returns the current configuration.
// PUT updates the configuration (partial update supported).
func (s *Server) handleRulesConfig(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		s.handleGetRulesConfig(w, r)
	} else if r.Method == http.MethodPut {
		s.handlePutRulesConfig(w, r)
	} else {
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

// handleGetRulesConfig returns the current rule configuration.
func (s *Server) handleGetRulesConfig(w http.ResponseWriter, r *http.Request) {
	cfg := s.analyzer.GetRulesConfig()
	resp := responseFromConfig(cfg)
	
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		s.logger.Error("error encoding rules config response", "error", err)
	}
}

// handlePutRulesConfig updates the rule configuration.
func (s *Server) handlePutRulesConfig(w http.ResponseWriter, r *http.Request) {
	var req RuleConfigRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.writeError(w, http.StatusBadRequest, fmt.Sprintf("Invalid request: %v", err))
		return
	}
	defer r.Body.Close()
	
	// Get current config and apply updates
	currentCfg := s.analyzer.GetRulesConfig()
	newCfg := s.configFromRequest(req, currentCfg)
	
	// Validate thresholds
	if err := validateRulesConfig(newCfg); err != nil {
		s.writeError(w, http.StatusBadRequest, fmt.Sprintf("Invalid config: %v", err))
		return
	}
	
	// Update the analyzer
	if err := s.analyzer.SetRulesConfig(newCfg); err != nil {
		s.writeError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to update config: %v", err))
		return
	}
	
	resp := responseFromConfig(newCfg)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		s.logger.Error("error encoding rules config response", "error", err)
	}
}

// validateRulesConfig validates rule configuration values.
func validateRulesConfig(cfg rules.Config) error {
	if cfg.PaymentBurstCount < 1 {
		return fmt.Errorf("payment_burst_count must be >= 1, got %d", cfg.PaymentBurstCount)
	}
	if cfg.PaymentBurstWindow < time.Minute {
		return fmt.Errorf("payment_burst_window must be >= 1 minute")
	}
	
	if cfg.DustingAmount < 0 {
		return fmt.Errorf("dusting_amount must be >= 0")
	}
	if cfg.DustingRecipients < 1 {
		return fmt.Errorf("dusting_recipients must be >= 1")
	}
	if cfg.DustingWindow < time.Minute {
		return fmt.Errorf("dusting_window must be >= 1 minute")
	}
	
	if cfg.AccountFanoutCount < 1 {
		return fmt.Errorf("account_fanout_count must be >= 1")
	}
	if cfg.AccountFanoutWindow < time.Minute {
		return fmt.Errorf("account_fanout_window must be >= 1 minute")
	}
	
	if cfg.RoundTripCount < 1 {
		return fmt.Errorf("round_trip_count must be >= 1")
	}
	if cfg.RoundTripWindow < time.Minute {
		return fmt.Errorf("round_trip_window must be >= 1 minute")
	}
	
	if cfg.LargeTransferMultiple < 1 {
		return fmt.Errorf("large_transfer_multiple must be >= 1")
	}
	if cfg.LargeTransferMinimum < 0 {
		return fmt.Errorf("large_transfer_minimum must be >= 0")
	}
	if cfg.LargeTransferMinOps < 1 {
		return fmt.Errorf("large_transfer_min_ops must be >= 1")
	}
	
	return nil
}

// writeError writes an error response in standard format.
func (s *Server) writeError(w http.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	resp := map[string]string{"detail": message}
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		s.logger.Error("error encoding error response", "error", err)
	}
}
