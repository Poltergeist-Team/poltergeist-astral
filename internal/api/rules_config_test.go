package api

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/poltergeist-astral/poltergeist-astral/internal/analyzer"
	"github.com/poltergeist-astral/poltergeist-astral/internal/config"
	"github.com/poltergeist-astral/poltergeist-astral/internal/horizon"
	"github.com/poltergeist-astral/poltergeist-astral/internal/rules"
)

func setupTestServer(t *testing.T) (*httptest.Server, func()) {
	cfg := newRulesConfigTestConfig()
	logger := newRulesConfigTestLogger()
	server := New(cfg, logger)

	ts := httptest.NewServer(server.srv.Handler)
	return ts, ts.Close
}

func createTestAnalyzer() *analyzer.Analyzer {
	horizonClient := horizon.NewClient("https://horizon-testnet.stellar.org", "https://public-horizon.stellar.org", "dev")
	return analyzer.NewAnalyzer(horizonClient, rules.DefaultConfig(), 1*time.Hour)
}

func createTestServerWithConfig(cfg *config.Config) *Server {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return New(cfg, logger)
}

func newRulesConfigTestConfig() *config.Config {
	return &config.Config{
		Addr:              "127.0.0.1:0",
		HorizonTestnetURL: "https://horizon-testnet.stellar.org",
		HorizonMainnetURL: "https://public-horizon.stellar.org",
		HTTPTimeout:       10 * time.Second,
		CacheTTL:          1 * time.Hour,
		AllowMainnet:      false,
		RateLimitRPS:      2,
		MaxOps:            1000,
	}
}

func newRulesConfigTestLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestGetRulesConfig(t *testing.T) {
	server, cleanup := setupTestServer(t)
	defer cleanup()

	resp, err := http.Get(server.URL + "/rules/config")
	if err != nil {
		t.Fatalf("GET /rules/config failed: %v", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}

	var body RuleConfigResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	// Verify defaults
	if body.PaymentBurstCount != 30 {
		t.Errorf("expected PaymentBurstCount=30, got %d", body.PaymentBurstCount)
	}
	if body.PaymentBurstMinutes != 5 {
		t.Errorf("expected PaymentBurstMinutes=5, got %d", body.PaymentBurstMinutes)
	}
	if body.DustingAmount != 0.001 {
		t.Errorf("expected DustingAmount=0.001, got %f", body.DustingAmount)
	}
}

func TestPutRulesConfigPartial(t *testing.T) {
	server, cleanup := setupTestServer(t)
	defer cleanup()

	req := RuleConfigRequest{
		PaymentBurstCount: intPtr(50),
		DustingAmount:     floatPtr(0.01),
	}

	body, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("failed to marshal request: %v", err)
	}

	httpReq, err := http.NewRequest("PUT", server.URL+"/rules/config", bytes.NewBuffer(body))
	if err != nil {
		t.Fatalf("failed to create request: %v", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(httpReq)
	if err != nil {
		t.Fatalf("PUT /rules/config failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}

	var respBody RuleConfigResponse
	if err := json.NewDecoder(resp.Body).Decode(&respBody); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	// Verify updates
	if respBody.PaymentBurstCount != 50 {
		t.Errorf("expected PaymentBurstCount=50, got %d", respBody.PaymentBurstCount)
	}
	if respBody.DustingAmount != 0.01 {
		t.Errorf("expected DustingAmount=0.01, got %f", respBody.DustingAmount)
	}
	// Verify unchanged values
	if respBody.DustingRecipients != 20 {
		t.Errorf("expected DustingRecipients=20 (unchanged), got %d", respBody.DustingRecipients)
	}
}

func TestPutRulesConfigFull(t *testing.T) {
	server, cleanup := setupTestServer(t)
	defer cleanup()

	req := RuleConfigRequest{
		PaymentBurstCount:     intPtr(60),
		PaymentBurstMinutes:   intPtr(10),
		DustingAmount:         floatPtr(0.002),
		DustingRecipients:     intPtr(25),
		DustingHours:          intPtr(2),
		AccountFanoutCount:    intPtr(15),
		AccountFanoutHours:    intPtr(2),
		RoundTripCount:        intPtr(8),
		RoundTripHours:        intPtr(2),
		LargeTransferMultiple: floatPtr(15),
		LargeTransferMinimum:  floatPtr(2000),
		LargeTransferMinOps:   intPtr(15),
	}

	body, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("failed to marshal request: %v", err)
	}

	httpReq, err := http.NewRequest("PUT", server.URL+"/rules/config", bytes.NewBuffer(body))
	if err != nil {
		t.Fatalf("failed to create request: %v", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(httpReq)
	if err != nil {
		t.Fatalf("PUT /rules/config failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}

	var respBody RuleConfigResponse
	if err := json.NewDecoder(resp.Body).Decode(&respBody); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	// Verify all updates
	if respBody.PaymentBurstCount != 60 {
		t.Errorf("expected PaymentBurstCount=60, got %d", respBody.PaymentBurstCount)
	}
	if respBody.PaymentBurstMinutes != 10 {
		t.Errorf("expected PaymentBurstMinutes=10, got %d", respBody.PaymentBurstMinutes)
	}
	if respBody.DustingAmount != 0.002 {
		t.Errorf("expected DustingAmount=0.002, got %f", respBody.DustingAmount)
	}
	if respBody.DustingRecipients != 25 {
		t.Errorf("expected DustingRecipients=25, got %d", respBody.DustingRecipients)
	}
	if respBody.DustingHours != 2 {
		t.Errorf("expected DustingHours=2, got %d", respBody.DustingHours)
	}
	if respBody.AccountFanoutCount != 15 {
		t.Errorf("expected AccountFanoutCount=15, got %d", respBody.AccountFanoutCount)
	}
	if respBody.AccountFanoutHours != 2 {
		t.Errorf("expected AccountFanoutHours=2, got %d", respBody.AccountFanoutHours)
	}
	if respBody.RoundTripCount != 8 {
		t.Errorf("expected RoundTripCount=8, got %d", respBody.RoundTripCount)
	}
	if respBody.RoundTripHours != 2 {
		t.Errorf("expected RoundTripHours=2, got %d", respBody.RoundTripHours)
	}
	if respBody.LargeTransferMultiple != 15 {
		t.Errorf("expected LargeTransferMultiple=15, got %f", respBody.LargeTransferMultiple)
	}
	if respBody.LargeTransferMinimum != 2000 {
		t.Errorf("expected LargeTransferMinimum=2000, got %f", respBody.LargeTransferMinimum)
	}
	if respBody.LargeTransferMinOps != 15 {
		t.Errorf("expected LargeTransferMinOps=15, got %d", respBody.LargeTransferMinOps)
	}
}

func TestPutRulesConfigInvalid(t *testing.T) {
	tests := []struct {
		name    string
		req     RuleConfigRequest
		wantErr string
	}{
		{
			name:    "negative payment burst count",
			req:     RuleConfigRequest{PaymentBurstCount: intPtr(-1)},
			wantErr: "payment_burst_count must be >= 1, got -1",
		},
		{
			name:    "zero dusting recipients",
			req:     RuleConfigRequest{DustingRecipients: intPtr(0)},
			wantErr: "dusting_recipients must be >= 1",
		},
		{
			name:    "negative large transfer multiple",
			req:     RuleConfigRequest{LargeTransferMultiple: floatPtr(-5)},
			wantErr: "large_transfer_multiple must be >= 1",
		},
		{
			name:    "zero account fanout count",
			req:     RuleConfigRequest{AccountFanoutCount: intPtr(0)},
			wantErr: "account_fanout_count must be >= 1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server, cleanup := setupTestServer(t)
			defer cleanup()

			body, err := json.Marshal(tt.req)
			if err != nil {
				t.Fatalf("failed to marshal request: %v", err)
			}

			httpReq, err := http.NewRequest("PUT", server.URL+"/rules/config", bytes.NewBuffer(body))
			if err != nil {
				t.Fatalf("failed to create request: %v", err)
			}
			httpReq.Header.Set("Content-Type", "application/json")

			client := &http.Client{}
			resp, err := client.Do(httpReq)
			if err != nil {
				t.Fatalf("PUT /rules/config failed: %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusBadRequest {
				t.Errorf("expected status %d, got %d", http.StatusBadRequest, resp.StatusCode)
			}

			var respBody map[string]string
			if err := json.NewDecoder(resp.Body).Decode(&respBody); err != nil {
				t.Fatalf("failed to decode response: %v", err)
			}

			detail, ok := respBody["detail"]
			if !ok {
				t.Fatalf("response missing 'detail' field")
			}

			if detail != tt.wantErr {
				t.Errorf("expected error %q, got %q", tt.wantErr, detail)
			}
		})
	}
}

func TestPutRulesConfigInvalidJSON(t *testing.T) {
	server, cleanup := setupTestServer(t)
	defer cleanup()

	resp, err := http.NewRequest("PUT", server.URL+"/rules/config", bytes.NewBufferString("invalid json"))
	if err != nil {
		t.Fatalf("failed to create request: %v", err)
	}
	resp.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	httpResp, err := client.Do(resp)
	if err != nil {
		t.Fatalf("PUT /rules/config failed: %v", err)
	}
	defer func() {
		_ = httpResp.Body.Close()
	}()

	if httpResp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, httpResp.StatusCode)
	}
}

func TestPutRulesConfigMethodNotAllowed(t *testing.T) {
	server, cleanup := setupTestServer(t)
	defer cleanup()

	req, err := http.NewRequest("POST", server.URL+"/rules/config", nil)
	if err != nil {
		t.Fatalf("failed to create request: %v", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("POST /rules/config failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("expected status %d, got %d", http.StatusMethodNotAllowed, resp.StatusCode)
	}
}

func TestRulesConfigCacheClear(t *testing.T) {
	// Manually test analyzer methods
	testAnalyzer := createTestAnalyzer()

	// Get initial config
	initialCfg := testAnalyzer.GetRulesConfig()
	if initialCfg.PaymentBurstCount != 30 {
		t.Errorf("expected initial PaymentBurstCount=30, got %d", initialCfg.PaymentBurstCount)
	}

	// Set new config
	newCfg := initialCfg
	newCfg.PaymentBurstCount = 100
	if err := testAnalyzer.SetRulesConfig(newCfg); err != nil {
		t.Fatalf("SetRulesConfig failed: %v", err)
	}

	// Verify config updated
	retrievedCfg := testAnalyzer.GetRulesConfig()
	if retrievedCfg.PaymentBurstCount != 100 {
		t.Errorf("expected PaymentBurstCount=100 after update, got %d", retrievedCfg.PaymentBurstCount)
	}
}

func TestConfigFromRequest(t *testing.T) {
	cfg := newRulesConfigTestConfig()
	server := createTestServerWithConfig(cfg)

	current := rules.DefaultConfig()

	req := RuleConfigRequest{
		PaymentBurstCount:   intPtr(100),
		PaymentBurstMinutes: intPtr(15),
	}

	result := server.configFromRequest(req, current)

	if result.PaymentBurstCount != 100 {
		t.Errorf("expected PaymentBurstCount=100, got %d", result.PaymentBurstCount)
	}

	if result.PaymentBurstWindow != 15*time.Minute {
		t.Errorf("expected PaymentBurstWindow=15m, got %v", result.PaymentBurstWindow)
	}

	// Check unchanged field
	if result.DustingRecipients != current.DustingRecipients {
		t.Errorf("expected DustingRecipients unchanged, got %d", result.DustingRecipients)
	}
}

func TestResponseFromConfig(t *testing.T) {
	cfg := rules.Config{
		PaymentBurstCount:     30,
		PaymentBurstWindow:    5 * time.Minute,
		DustingAmount:         0.001,
		DustingRecipients:     20,
		DustingWindow:         1 * time.Hour,
		AccountFanoutCount:    10,
		AccountFanoutWindow:   1 * time.Hour,
		RoundTripCount:        5,
		RoundTripWindow:       1 * time.Hour,
		LargeTransferMultiple: 10,
		LargeTransferMinimum:  1000,
		LargeTransferMinOps:   10,
	}

	resp := responseFromConfig(cfg)

	if resp.PaymentBurstCount != 30 {
		t.Errorf("expected PaymentBurstCount=30, got %d", resp.PaymentBurstCount)
	}

	if resp.PaymentBurstMinutes != 5 {
		t.Errorf("expected PaymentBurstMinutes=5, got %d", resp.PaymentBurstMinutes)
	}

	if resp.DustingHours != 1 {
		t.Errorf("expected DustingHours=1, got %d", resp.DustingHours)
	}

	if resp.AccountFanoutHours != 1 {
		t.Errorf("expected AccountFanoutHours=1, got %d", resp.AccountFanoutHours)
	}
}

func TestValidateRulesConfig(t *testing.T) {
	tests := []struct {
		name    string
		cfg     rules.Config
		wantErr string
	}{
		{
			name: "valid config",
			cfg:  rules.DefaultConfig(),
		},
		{
			name: "invalid payment_burst_count",
			cfg: func() rules.Config {
				cfg := rules.DefaultConfig()
				cfg.PaymentBurstCount = 0
				return cfg
			}(),
			wantErr: "payment_burst_count must be >= 1, got 0",
		},
		{
			name: "invalid dusting_window",
			cfg: func() rules.Config {
				cfg := rules.DefaultConfig()
				cfg.DustingWindow = 0
				return cfg
			}(),
			wantErr: "dusting_window must be >= 1 minute",
		},
		{
			name: "invalid large_transfer_multiple",
			cfg: func() rules.Config {
				cfg := rules.DefaultConfig()
				cfg.LargeTransferMultiple = 0.5
				return cfg
			}(),
			wantErr: "large_transfer_multiple must be >= 1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateRulesConfig(tt.cfg)
			if err == nil && tt.wantErr != "" {
				t.Errorf("expected error %q, got nil", tt.wantErr)
			}
			if err != nil && tt.wantErr == "" {
				t.Errorf("expected no error, got %v", err)
			}
			if err != nil && err.Error() != tt.wantErr {
				t.Errorf("expected error %q, got %q", tt.wantErr, err.Error())
			}
		})
	}
}

// Helper functions
func intPtr(i int) *int {
	return &i
}

func floatPtr(f float64) *float64 {
	return &f
}
