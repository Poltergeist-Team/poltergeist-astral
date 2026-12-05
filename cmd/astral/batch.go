// Package main provides the Poltergeist Astral CLI application.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/poltergeist-astral/poltergeist-astral/internal/analyzer"
	"github.com/poltergeist-astral/poltergeist-astral/internal/horizon"
	"github.com/poltergeist-astral/poltergeist-astral/internal/rules"
)

// BatchResult holds the result for a single account analysis
type BatchResult struct {
	Account   string    `json:"account"`
	Network   string    `json:"network"`
	Status    string    `json:"status"` // "success", "error"
	Error     string    `json:"error,omitempty"`
	Risk      int       `json:"risk,omitempty"`
	Findings  int       `json:"findings,omitempty"`
	Duration  float64   `json:"duration_ms,omitempty"`
	Timestamp time.Time `json:"timestamp"`
}

// BatchAnalysisResults holds all results
type BatchAnalysisResults struct {
	Total     int           `json:"total"`
	Success   int           `json:"success"`
	Failed    int           `json:"failed"`
	Results   []BatchResult `json:"results"`
	StartTime time.Time     `json:"start_time"`
	EndTime   time.Time     `json:"end_time"`
	Duration  float64       `json:"duration_seconds"`
}

// cmdBatch analyzes multiple accounts from a file or stdin
func cmdBatch(logger *slog.Logger) {
	var inputFile, outputFile, network string
	maxOps := 1000
	allowMainnet := false

	for i := 0; i < len(os.Args); i++ {
		switch os.Args[i] {
		case "--input":
			if i+1 < len(os.Args) {
				inputFile = os.Args[i+1]
				i++
			}
		case "--output":
			if i+1 < len(os.Args) {
				outputFile = os.Args[i+1]
				i++
			}
		case "--network":
			if i+1 < len(os.Args) {
				network = os.Args[i+1]
				i++
			}
		case "--max-ops":
			if i+1 < len(os.Args) {
				_, _ = fmt.Sscanf(os.Args[i+1], "%d", &maxOps)
				i++
			}
		case "--allow-mainnet":
			allowMainnet = true
		}
	}

	// Validate network
	if network == "" {
		network = "testnet"
	}
	if network != "testnet" && network != "mainnet" {
		fmt.Printf("Error: invalid network '%s'. Use 'testnet' or 'mainnet'\n", network)
		os.Exit(1)
	}

	// Check mainnet restriction
	if network == "mainnet" && !allowMainnet {
		fmt.Printf("Error: mainnet requires --allow-mainnet flag\n")
		os.Exit(1)
	}

	// Open input
	var inputReader io.Reader = os.Stdin
	if inputFile != "" {
		file, err := os.Open(inputFile)
		if err != nil {
			fmt.Printf("Error: failed to open input file: %v\n", err)
			os.Exit(1)
		}
		defer func() {
			_ = file.Close()
		}()
		inputReader = file
	}

	// Create analyzer
	horizonClient := horizon.NewClient(
		"https://horizon-testnet.stellar.org",
		"https://horizon.stellar.org",
		"1.0",
	)
	rulesConfig := rules.DefaultConfig()
	astralAnalyzer := analyzer.NewAnalyzer(horizonClient, rulesConfig, 10*time.Minute)

	// Read accounts
	var accounts []string
	scanner := bufio.NewScanner(inputReader)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" && !strings.HasPrefix(line, "#") {
			accounts = append(accounts, line)
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Printf("Error: failed to read input: %v\n", err)
		os.Exit(1)
	}

	if len(accounts) == 0 {
		fmt.Printf("Error: no accounts provided\n")
		os.Exit(1)
	}

	logger.Info("batch analysis started", "account_count", len(accounts), "network", network)

	// Analyze all accounts
	startTime := time.Now()
	results := analyzeBatch(logger, astralAnalyzer, network, accounts, maxOps)
	endTime := time.Now()

	results.StartTime = startTime
	results.EndTime = endTime
	results.Duration = endTime.Sub(startTime).Seconds()

	// Output results
	if outputFile != "" {
		if err := writeResultsToFile(outputFile, results); err != nil {
			fmt.Printf("Error: failed to write results: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Results written to %s\n", outputFile)
	} else {
		writeResultsToStdout(results)
	}

	// Print summary
	fmt.Printf("\nBatch Analysis Summary\n")
	fmt.Printf("  Total: %d\n", results.Total)
	fmt.Printf("  Success: %d\n", results.Success)
	fmt.Printf("  Failed: %d\n", results.Failed)
	fmt.Printf("  Duration: %.2fs\n", results.Duration)
}

// analyzeBatch analyzes multiple accounts concurrently
func analyzeBatch(logger *slog.Logger, a *analyzer.Analyzer, network string, accounts []string, maxOps int) *BatchAnalysisResults {
	results := &BatchAnalysisResults{
		Total:   len(accounts),
		Results: make([]BatchResult, 0, len(accounts)),
	}

	for _, account := range accounts {
		result := analyzeSingleBatch(logger, a, network, account, maxOps)
		results.Results = append(results.Results, result)

		if result.Status == "success" {
			results.Success++
		} else {
			results.Failed++
		}
	}

	return results
}

// analyzeSingleBatch analyzes a single account
func analyzeSingleBatch(logger *slog.Logger, a *analyzer.Analyzer, network, account string, maxOps int) BatchResult {
	start := time.Now()
	result := BatchResult{
		Account:   account,
		Network:   network,
		Timestamp: time.Now().UTC(),
	}

	// Validate account
	if err := validateAccountInput(account); err != nil {
		result.Status = "error"
		result.Error = err.Error()
		result.Duration = time.Since(start).Seconds() * 1000
		return result
	}

	// Analyze
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	analysisResult, err := a.Analyze(ctx, network, account, maxOps)
	if err != nil {
		result.Status = "error"
		result.Error = err.Error()
		result.Duration = time.Since(start).Seconds() * 1000
		logger.Warn("analysis failed", "account", account, "error", err)
		return result
	}

	result.Status = "success"
	// Calculate risk score based on number of findings (simple approach: 10 points per finding, capped at 100)
	result.Risk = len(analysisResult.Findings) * 10
	if result.Risk > 100 {
		result.Risk = 100
	}
	result.Findings = len(analysisResult.Findings)
	result.Duration = time.Since(start).Seconds() * 1000

	logger.Info("analysis complete",
		"account", account,
		"risk", result.Risk,
		"findings", len(analysisResult.Findings),
		"duration_ms", result.Duration,
	)

	return result
}

// writeResultsToFile writes results to a JSON file
func writeResultsToFile(filepath string, results *BatchAnalysisResults) error {
	data, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal results: %w", err)
	}

	if err := os.WriteFile(filepath, data, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

// writeResultsToStdout writes results to stdout as formatted JSON
func writeResultsToStdout(results *BatchAnalysisResults) {
	data, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		fmt.Printf("Error: failed to marshal results: %v\n", err)
		return
	}
	_, _ = fmt.Println(string(data))
}
