package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/poltergeist-astral/poltergeist-astral/internal/analyzer"
	"github.com/poltergeist-astral/poltergeist-astral/internal/config"
	"github.com/poltergeist-astral/poltergeist-astral/internal/demo"
	"github.com/poltergeist-astral/poltergeist-astral/internal/horizon"
	"github.com/poltergeist-astral/poltergeist-astral/internal/metrics"
	"github.com/poltergeist-astral/poltergeist-astral/internal/result"
	"github.com/poltergeist-astral/poltergeist-astral/internal/rules"
	"github.com/poltergeist-astral/poltergeist-astral/internal/stellar"
)

// Server wraps the HTTP server and configuration.
type Server struct {
	cfg       *config.Config
	logger    *slog.Logger
	mux       *http.ServeMux
	srv       *http.Server
	analyzer  *analyzer.Analyzer
	demoResult *result.AnalysisResult
	metrics   *metrics.Metrics

	// Rate limiting
	rateLimitMu    sync.RWMutex
	rateLimitState map[string]*rateLimitBucket
}

type rateLimitBucket struct {
	count  int
	resetAt time.Time
}

// New creates a new Server with the given configuration.
func New(cfg *config.Config, logger *slog.Logger) *Server {
	// Create horizon client
	horizonClient := horizon.NewClient(cfg.HorizonTestnetURL, cfg.HorizonMainnetURL, "dev")
	horizonClient.SetHTTPTimeout(cfg.HTTPTimeout)

	// Create analyzer
	analysisEngine := analyzer.NewAnalyzer(horizonClient, rules.DefaultConfig(), cfg.CacheTTL)

	// Generate demo result
	demoResult := demo.GenerateDemoResult()

	s := &Server{
		cfg:            cfg,
		logger:         logger,
		mux:            http.NewServeMux(),
		analyzer:       analysisEngine,
		demoResult:     demoResult,
		metrics:        metrics.New(),
		rateLimitState: make(map[string]*rateLimitBucket),
	}

	// Register handlers
	s.mux.HandleFunc("GET /healthz", s.handleHealthz)
	s.mux.HandleFunc("GET /metrics", s.handleMetrics)
	s.mux.HandleFunc("POST /analyze", s.handleAnalyze)
	s.mux.HandleFunc("GET /demo/stellar_demo", s.handleDemoResult)
	s.mux.HandleFunc("GET /rules/config", s.handleRulesConfig)
	s.mux.HandleFunc("PUT /rules/config", s.handleRulesConfig)
	s.mux.HandleFunc("GET /stats/{account}", s.handleStats)
	s.mux.HandleFunc("POST /compare", s.handleCompare)
	s.mux.HandleFunc("POST /batch/analyze", s.handleBatch)

	// Wrap with middleware
	var handler http.Handler = s.mux
	handler = corsMiddleware(cfg, handler)
	handler = securityHeadersMiddleware(handler)
	handler = requestIDMiddleware(handler)
	handler = loggingMiddleware(logger, handler)
	handler = panicRecoveryMiddleware(logger, handler)
	handler = bodyLimitMiddleware(16*1024, handler) // 16 KB

	s.srv = &http.Server{
		Addr:         cfg.Addr,
		Handler:      handler,
		ReadTimeout:  cfg.HTTPTimeout,
		WriteTimeout: cfg.HTTPTimeout,
		IdleTimeout:  cfg.HTTPTimeout * 2,
	}

	return s
}

// ListenAndServe starts the server and blocks until it is stopped.
func (s *Server) ListenAndServe(ctx context.Context) error {
	// Listen for shutdown signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Start server in a goroutine
	errChan := make(chan error, 1)
	go func() {
		s.logger.Info("server starting", "addr", s.cfg.Addr)
		errChan <- s.srv.ListenAndServe()
	}()

	// Wait for signal or server error
	select {
	case err := <-errChan:
		if err != nil && err != http.ErrServerClosed {
			return fmt.Errorf("server error: %w", err)
		}
		return nil
	case <-sigChan:
		s.logger.Info("shutdown signal received")
	case <-ctx.Done():
		s.logger.Info("context cancelled")
	}

	// Graceful shutdown
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := s.srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown error: %w", err)
	}

	s.logger.Info("server stopped")
	return nil
}

func (s *Server) handleHealthz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (s *Server) handleMetrics(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(s.metrics.GetPrometheusMetrics()))
}

func (s *Server) handleAnalyze(w http.ResponseWriter, r *http.Request) {
	// Check rate limit
	ip := getClientIP(r)
	if !s.checkRateLimit(ip) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusTooManyRequests)
		json.NewEncoder(w).Encode(map[string]string{"detail": "Rate limit exceeded"})
		return
	}

	// Parse request
	var req struct {
		Account string `json:"account"`
		Network string `json:"network"`
		MaxOps  int    `json:"maxOps"`
	}
	req.Network = "testnet"
	req.MaxOps = 1000

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		json.NewEncoder(w).Encode(map[string]string{"detail": "Invalid request body"})
		return
	}

	// Validate account
	if err := stellar.ValidateAccount(req.Account); err != nil {
		if err.Error() == "That looks like a secret key. Never share it. Enter a public account address that starts with G." {
			// Don't echo the secret
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnprocessableEntity)
			json.NewEncoder(w).Encode(map[string]string{"detail": err.Error()})
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		json.NewEncoder(w).Encode(map[string]string{"detail": err.Error()})
		return
	}

	// Check mainnet
	if req.Network == "mainnet" && !s.cfg.AllowMainnet {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		json.NewEncoder(w).Encode(map[string]string{"detail": "Mainnet is not enabled on this server"})
		return
	}

	// Parse search filters from query parameters
	filter, err := ParseSearchFilter(r.URL.Query())
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"detail": fmt.Sprintf("Invalid filter: %v", err)})
		return
	}

	// Parse pagination parameters from query parameters
	pagination, err := ParsePaginationParams(r.URL.Query())
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"detail": fmt.Sprintf("Invalid pagination: %v", err)})
		return
	}

	// Parse temporal parameters from query parameters
	temporal, err := ParseTemporalFilter(r.URL.Query())
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"detail": fmt.Sprintf("Invalid temporal filter: %v", err)})
		return
	}

	// Analyze
	ctx, cancel := context.WithTimeout(r.Context(), s.cfg.HTTPTimeout)
	defer cancel()

	res, err := s.analyzer.Analyze(ctx, req.Network, req.Account, req.MaxOps)
	if err != nil {
		if herr, ok := err.(*horizon.HorizonError); ok {
			switch herr.Type {
			case horizon.ErrTypeNotFound:
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusNotFound)
				json.NewEncoder(w).Encode(map[string]string{"detail": "That account was not found on this network."})
				return
			case horizon.ErrTypeRateLimited:
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusTooManyRequests)
				json.NewEncoder(w).Encode(map[string]string{"detail": "Horizon is rate limiting. Try again later."})
				return
			case horizon.ErrTypeUpstream:
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadGateway)
				json.NewEncoder(w).Encode(map[string]string{"detail": "Stellar network data is temporarily unavailable. Try again."})
				return
			}
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"detail": "Internal server error"})
		return
	}

	// Apply filters if any
	res = filter.Apply(res)

	// Apply temporal filter if any
	res = temporal.Apply(res)

	// Apply pagination if page or page_size parameters are present
	var responseBody interface{} = res
	if r.URL.Query().Get("page") != "" || r.URL.Query().Get("page_size") != "" {
		responseBody = PaginateResult(res, pagination)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(responseBody)
}

func (s *Server) handleDemoResult(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(s.demoResult)
}

func (s *Server) checkRateLimit(ip string) bool {
	s.rateLimitMu.Lock()
	defer s.rateLimitMu.Unlock()

	now := time.Now()

	// Clean up old entries (memory leak prevention)
	for ip, bucket := range s.rateLimitState {
		if now.After(bucket.resetAt) {
			delete(s.rateLimitState, ip)
		}
	}

	bucket, exists := s.rateLimitState[ip]

	if !exists || now.After(bucket.resetAt) {
		s.rateLimitState[ip] = &rateLimitBucket{
			count:   1,
			resetAt: now.Add(time.Second),
		}
		return true
	}

	if bucket.count >= s.cfg.RateLimitRPS {
		return false
	}

	bucket.count++
	return true
}

func getClientIP(r *http.Request) string {
	// Try X-Forwarded-For first
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		return xff
	}
	// Fall back to RemoteAddr
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	if ip == "" {
		ip = r.RemoteAddr
	}
	return ip
}

// Middleware

func requestIDMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := r.Header.Get("X-Request-ID")
		if requestID == "" {
			requestID = fmt.Sprintf("%d", time.Now().UnixNano())
		}
		ctx := context.WithValue(r.Context(), "request_id", requestID)
		w.Header().Set("X-Request-ID", requestID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func loggingMiddleware(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		requestID := r.Context().Value("request_id").(string)

		// Wrap response writer to capture status code
		wrapped := &statusWriter{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(wrapped, r)

		duration := time.Since(start)
		logger.Info("request",
			"request_id", requestID,
			"method", r.Method,
			"path", r.URL.Path,
			"status", wrapped.status,
			"duration_ms", duration.Milliseconds(),
		)
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func corsMiddleware(cfg *config.Config, next http.Handler) http.Handler {
	allowedOrigins := make(map[string]bool)
	for _, origin := range cfg.CORSOrigins {
		allowedOrigins[origin] = true
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && allowedOrigins[origin] {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		}

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func securityHeadersMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("X-XSS-Protection", "1; mode=block")
		next.ServeHTTP(w, r)
	})
}

func panicRecoveryMiddleware(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				requestID := r.Context().Value("request_id").(string)
				logger.Error("panic recovered",
					"request_id", requestID,
					"error", fmt.Sprintf("%v", err),
				)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				json.NewEncoder(w).Encode(map[string]string{"detail": "internal server error"})
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func bodyLimitMiddleware(limit int64, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, limit)
		defer r.Body.Close()

		// Try to read to trigger limit check early
		if r.ContentLength > limit {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusRequestEntityTooLarge)
			json.NewEncoder(w).Encode(map[string]string{"detail": "request body too large"})
			return
		}

		next.ServeHTTP(w, r)
	})
}
