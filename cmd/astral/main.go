package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"text/tabwriter"
	"time"

	"github.com/poltergeist-astral/poltergeist-astral/internal/analyzer"
	"github.com/poltergeist-astral/poltergeist-astral/internal/api"
	"github.com/poltergeist-astral/poltergeist-astral/internal/config"
	"github.com/poltergeist-astral/poltergeist-astral/internal/horizon"
	"github.com/poltergeist-astral/poltergeist-astral/internal/result"
	"github.com/poltergeist-astral/poltergeist-astral/internal/rules"
	"github.com/poltergeist-astral/poltergeist-astral/internal/stellar"
)

var (
	// Version is set at build time via -ldflags
	Version = "dev"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "version":
		fmt.Printf("astral %s\n", Version)
	case "serve":
		cmdServe(logger)
	case "analyze":
		cmdAnalyze(logger)
	case "batch":
		cmdBatch(logger)
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}

func cmdServe(logger *slog.Logger) {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	addr := fs.String("addr", "", "listen address (overrides ASTRAL_ADDR)")
	fs.Parse(os.Args[2:])

	cfg, err := config.Load()
	if err != nil {
		logger.Error("config error", "error", err)
		os.Exit(1)
	}

	if *addr != "" {
		cfg.Addr = *addr
	}

	server := api.New(cfg, logger)
	ctx := context.Background()

	if err := server.ListenAndServe(ctx); err != nil {
		logger.Error("server error", "error", err)
		os.Exit(1)
	}
}

func cmdAnalyze(logger *slog.Logger) {
	fs := flag.NewFlagSet("analyze", flag.ExitOnError)
	network := fs.String("network", "testnet", "network: testnet or mainnet")
	maxOps := fs.Int("max-ops", 1000, "maximum operations to scan")
	format := fs.String("format", "json", "output format: json or summary")
	fs.Parse(os.Args[2:])

	if fs.NArg() < 1 {
		fmt.Fprintf(os.Stderr, "usage: astral analyze <account> [--network testnet|mainnet] [--max-ops N] [--format json|summary]\n")
		os.Exit(2)
	}

	account := fs.Arg(0)

	// Validate account address
	if err := validateAccountInput(account); err != nil {
		fmt.Fprintf(os.Stderr, "invalid account: %v\n", err)
		os.Exit(2)
	}

	// Validate network
	if *network != "testnet" && *network != "mainnet" {
		fmt.Fprintf(os.Stderr, "network must be 'testnet' or 'mainnet', got: %s\n", *network)
		os.Exit(2)
	}

	// Validate maxOps
	if *maxOps < 1 {
		fmt.Fprintf(os.Stderr, "--max-ops must be >= 1, got: %d\n", *maxOps)
		os.Exit(2)
	}

	// Load config
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "config error: %v\n", err)
		os.Exit(1)
	}

	// Clamp maxOps to configured maximum
	if *maxOps > cfg.MaxOps {
		*maxOps = cfg.MaxOps
	}

	// Check mainnet
	if *network == "mainnet" && !cfg.AllowMainnet {
		fmt.Fprintf(os.Stderr, "mainnet analysis is not enabled. Set ASTRAL_ALLOW_MAINNET=true to enable.\n")
		os.Exit(2)
	}

	// Create analyzer
	horizonClient := horizon.NewClient(cfg.HorizonTestnetURL, cfg.HorizonMainnetURL, Version)
	horizonClient.SetHTTPTimeout(cfg.HTTPTimeout)
	rulesEng := analyzer.NewAnalyzer(horizonClient, rules.DefaultConfig(), cfg.CacheTTL)

	// Analyze
	ctx, cancel := context.WithTimeout(context.Background(), cfg.HTTPTimeout)
	defer cancel()

	result, err := rulesEng.Analyze(ctx, *network, account, *maxOps)
	if err != nil {
		fmt.Fprintf(os.Stderr, "analysis error: %v\n", err)
		os.Exit(1)
	}

	// Output
	if *format == "json" {
		data, _ := json.MarshalIndent(result, "", "  ")
		fmt.Println(string(data))
	} else if *format == "summary" {
		printSummary(result)
	} else {
		fmt.Fprintf(os.Stderr, "unknown format: %s\n", *format)
		os.Exit(2)
	}
}

func printSummary(res interface{}) {
	// Convert to result.AnalysisResult
	result, ok := res.(*result.AnalysisResult)
	if !ok {
		fmt.Fprintf(os.Stderr, "error: internal type conversion failed\n")
		return
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	defer w.Flush()

	// Header
	fmt.Fprintf(w, "ACCOUNT ANALYSIS SUMMARY\n")
	fmt.Fprintf(w, "========================\n\n")

	// Source info
	fmt.Fprintf(w, "Account:\t%s\n", result.Source.Account)
	fmt.Fprintf(w, "Network:\t%s\n", result.Source.Network)
	fmt.Fprintf(w, "Operations Scanned:\t%d\n", result.Source.ScannedOperations)

	if !result.Source.ScannedTimeRange.From.IsZero() {
		fmt.Fprintf(w, "Time Range:\t%s to %s\n",
			result.Source.ScannedTimeRange.From.Format("2006-01-02 15:04:05 UTC"),
			result.Source.ScannedTimeRange.To.Format("2006-01-02 15:04:05 UTC"),
		)
	}

	// Summary
	fmt.Fprintf(w, "\nFINDINGS SUMMARY\n")
	fmt.Fprintf(w, "================\n")
	fmt.Fprintf(w, "Total Findings:\t%d\n", result.Summary.TotalFindingsCount)
	fmt.Fprintf(w, "High Severity:\t%d\n", result.Summary.FindingsBySeverity["high"])
	fmt.Fprintf(w, "Medium Severity:\t%d\n", result.Summary.FindingsBySeverity["medium"])
	fmt.Fprintf(w, "Low Severity:\t%d\n", result.Summary.FindingsBySeverity["low"])

	// Findings by type
	if len(result.Summary.FindingsByType) > 0 {
		fmt.Fprintf(w, "\nFINDINGS BY TYPE\n")
		fmt.Fprintf(w, "================\n")
		for findType, count := range result.Summary.FindingsByType {
			if count > 0 {
				fmt.Fprintf(w, "%s:\t%d\n", findType, count)
			}
		}
	}

	// Top findings
	if len(result.Findings) > 0 {
		fmt.Fprintf(w, "\nTOP FINDINGS\n")
		fmt.Fprintf(w, "============\n")
		for i, finding := range result.Findings {
			if i >= 5 { // Show top 5
				break
			}
			fmt.Fprintf(w, "\n%d. %s [%s]\n", i+1, finding.Type, finding.Severity)
			fmt.Fprintf(w, "   %s\n", finding.Narrative)
		}
	} else {
		fmt.Fprintf(w, "\nNo suspicious patterns detected.\n")
	}
}

func printUsage() {
	fmt.Fprintf(os.Stderr, `Usage: astral <command> [options]

Commands:
  version                                    Print version
  serve [--addr]                             Start the HTTP server
  analyze <account> [--network] [--max-ops] [--format]  Analyze a Stellar account
  batch [--input FILE] [--output FILE] [--network] [--max-ops] [--allow-mainnet]  Batch analyze accounts
`)
}

// validateAccountInput checks if the account input is valid or provides helpful error message.
func validateAccountInput(account string) error {
	// Check for empty input
	if account == "" {
		return fmt.Errorf("account address is required")
	}

	// Check for secret key
	if len(account) > 0 && account[0] == 'S' {
		return fmt.Errorf("that looks like a secret key. Never share it. Enter a public account address that starts with G")
	}

	// Validate using stellar package
	return stellar.ValidateAccount(account)
}
