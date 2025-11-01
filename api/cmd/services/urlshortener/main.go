package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/Avyukth/url-shortener-go/app/api/mid"
	"github.com/Avyukth/url-shortener-go/foundation/logger"
	"github.com/Avyukth/url-shortener-go/foundation/web"
	"github.com/Avyukth/url-shortener-go/internal/storage"
)

var build = "develop"

func main() {
	log := logger.New("URLSHORTENER", slog.LevelInfo)
	ctx := context.Background()

	if err := run(ctx, log); err != nil {
		log.Error("startup", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, log *slog.Logger) error {
	log.Info("starting service",
		"version", build,
		"go_version", runtime.Version(),
		"num_cpu", runtime.NumCPU(),
		"max_procs", runtime.GOMAXPROCS(0),
	)
	defer log.Info("shutdown complete")

	// Configuration with environment variables and defaults
	cfg := struct {
		Web struct {
			Host            string        `default:"0.0.0.0:3000"`
			ReadTimeout     time.Duration `default:"5s"`
			WriteTimeout    time.Duration `default:"10s"`
			IdleTimeout     time.Duration `default:"120s"`
			ShutdownTimeout time.Duration `default:"20s"`
		}
		Log struct {
			Level string `default:"info"`
		}
	}{}

	// Load configuration from environment with defaults
	cfg.Web.Host = getEnvWithDefault("URLSHORTENER_WEB_HOST", "0.0.0.0:3000")
	cfg.Web.ReadTimeout = parseDurationWithDefault("URLSHORTENER_WEB_READ_TIMEOUT", "5s")
	cfg.Web.WriteTimeout = parseDurationWithDefault("URLSHORTENER_WEB_WRITE_TIMEOUT", "10s")
	cfg.Web.IdleTimeout = parseDurationWithDefault("URLSHORTENER_WEB_IDLE_TIMEOUT", "120s")
	cfg.Web.ShutdownTimeout = parseDurationWithDefault("URLSHORTENER_WEB_SHUTDOWN_TIMEOUT", "20s")
	cfg.Log.Level = getEnvWithDefault("URLSHORTENER_LOG_LEVEL", "info")

	log.Info("configuration loaded",
		"host", cfg.Web.Host,
		"read_timeout", cfg.Web.ReadTimeout,
		"write_timeout", cfg.Web.WriteTimeout,
		"idle_timeout", cfg.Web.IdleTimeout,
		"shutdown_timeout", cfg.Web.ShutdownTimeout,
		"log_level", cfg.Log.Level,
	)

	// Initialize storage
	log.Info("startup", "status", "initializing storage")
	store := storage.NewMemoryStore()

	// Setup HTTP router
	log.Info("startup", "status", "configuring routes")
	mux := http.NewServeMux()

	// Apply global middleware
	handler := mid.PanicRecovery(log)(web.RequestLogger(log)(mux))

	// Static routes first (to avoid conflicts with wildcard)

	// Health endpoint
	mux.HandleFunc("/v1/health", handleHealth)

	// OpenAPI spec endpoint
	mux.HandleFunc("/openapi.yaml", handleOpenAPI)

	// Swagger UI docs endpoint
	mux.HandleFunc("/docs", handleSwaggerUI)

	// Basic info endpoint (before wildcard)
	mux.HandleFunc("/", handleRoot(store))

	// Metrics endpoint - top 3 domains
	mux.HandleFunc("/v1/metrics", handleMetrics(store))

	// URL shortening endpoint
	shortenHandler := mid.RequestSizeLimit(1024)(handleShorten(store))
	mux.Handle("POST /v1/shorten", shortenHandler)

	// Create HTTP server
	log.Info("startup", "status", "initializing server")
	server := &http.Server{
		Addr:         cfg.Web.Host,
		Handler:      handler,
		ReadTimeout:  cfg.Web.ReadTimeout,
		WriteTimeout: cfg.Web.WriteTimeout,
		IdleTimeout:  cfg.Web.IdleTimeout,
	}

	// Setup graceful shutdown
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, syscall.SIGINT, syscall.SIGTERM)

	serverErrors := make(chan error, 1)

	// Start HTTP server in goroutine
	go func() {
		log.Info("startup", "status", "api router started", "host", cfg.Web.Host)
		serverErrors <- server.ListenAndServe()
	}()

	// Block until shutdown signal or server error
	select {
	case err := <-serverErrors:
		return fmt.Errorf("server error: %w", err)

	case sig := <-shutdown:
		log.Info("shutdown", "status", "shutdown started", "signal", sig)
		defer log.Info("shutdown", "status", "shutdown complete", "signal", sig)

		// Create shutdown context with timeout
		shutdownCtx, cancel := context.WithTimeout(ctx, cfg.Web.ShutdownTimeout)
		defer cancel()

		// Attempt graceful shutdown
		if err := server.Shutdown(shutdownCtx); err != nil {
			server.Close()
			return fmt.Errorf("could not stop server gracefully: %w", err)
		}
	}

	return nil
}

// generateShortCode creates a cryptographically secure 7-character short code
func generateShortCode() string {
	const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	result := make([]byte, 7)
	randomBytes := make([]byte, 7)

	// Generate cryptographically secure random bytes
	if _, err := rand.Read(randomBytes); err != nil {
		// Fallback to current time-based generation if crypto/rand fails
		// This should rarely happen in practice
		return fmt.Sprintf("%07d", time.Now().UnixNano()%10000000)
	}

	for i := range result {
		result[i] = chars[int(randomBytes[i])%len(chars)]
	}
	return string(result)
}

// extractDomain extracts domain from URL for metrics tracking
func extractDomain(longURL string) string {
	parsed, err := url.Parse(longURL)
	if err != nil {
		return ""
	}
	domain := parsed.Hostname()
	// Remove www. prefix if present
	return strings.TrimPrefix(domain, "www.")
}

// getEnvWithDefault returns environment variable value or default if not set
func getEnvWithDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// parseDurationWithDefault parses duration from environment or returns default
func parseDurationWithDefault(key, defaultValue string) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	duration, _ := time.ParseDuration(defaultValue)
	return duration
}

// HTTP Handlers

func handleHealth(w http.ResponseWriter, r *http.Request) {
	health := map[string]interface{}{
		"status": "ok",
		"build":  build,
	}
	web.Respond(w, health, http.StatusOK)
}

func handleOpenAPI(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "./docs/openapi.yaml")
}

func handleSwaggerUI(w http.ResponseWriter, r *http.Request) {
	html := `<!DOCTYPE html>
<html>
<head>
    <title>URL Shortener API Documentation</title>
    <link rel="stylesheet" type="text/css" href="https://unpkg.com/swagger-ui-dist@3.52.5/swagger-ui.css" />
    <style>
        html { box-sizing: border-box; overflow: -moz-scrollbars-vertical; overflow-y: scroll; }
        *, *:before, *:after { box-sizing: inherit; }
        body { margin:0; background: #fafafa; }
    </style>
</head>
<body>
    <div id="swagger-ui"></div>
    <script src="https://unpkg.com/swagger-ui-dist@3.52.5/swagger-ui-bundle.js"></script>
    <script src="https://unpkg.com/swagger-ui-dist@3.52.5/swagger-ui-standalone-preset.js"></script>
    <script>
        window.onload = function() {
            const ui = SwaggerUIBundle({
                url: '/openapi.yaml',
                dom_id: '#swagger-ui',
                deepLinking: true,
                presets: [
                    SwaggerUIBundle.presets.apis,
                    SwaggerUIStandalonePreset
                ],
                plugins: [
                    SwaggerUIBundle.plugins.DownloadUrl
                ],
                layout: "StandaloneLayout"
            });
        };
    </script>
</body>
</html>`
	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(html))
}

func handleRoot(store storage.URLStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			// This is for the wildcard pattern - redirect to resolution
			shortCode := r.URL.Path[1:] // Remove leading slash

			longURL, err := store.Get(r.Context(), shortCode)
			if err != nil {
				web.Respond(w, map[string]string{"error": "short URL not found"}, http.StatusNotFound)
				return
			}

			http.Redirect(w, r, longURL, http.StatusFound)
			return
		}

		info := map[string]interface{}{
			"service": "URL Shortener",
			"version": build,
			"status":  "running",
			"docs":    "/docs",
			"openapi": "/openapi.yaml",
		}
		web.Respond(w, info, http.StatusOK)
	}
}

func handleMetrics(store storage.URLStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		domains, err := store.GetTopDomains(r.Context(), 3)
		if err != nil {
			web.Respond(w, map[string]string{"error": "failed to get metrics"}, http.StatusInternalServerError)
			return
		}
		web.Respond(w, domains, http.StatusOK)
	}
}

func handleShorten(store storage.URLStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			LongURL string `json:"long_url"`
		}

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			web.Respond(w, map[string]string{"error": "invalid JSON"}, http.StatusBadRequest)
			return
		}

		// Validate URL
		if err := mid.ValidateURL(req.LongURL); err != nil {
			web.Respond(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
			return
		}

		// Check if URL already exists (idempotency)
		if existingCode, err := store.GetByLongURL(r.Context(), req.LongURL); err == nil {
			response := map[string]interface{}{
				"original_url": req.LongURL,
				"short_url":    fmt.Sprintf("http://%s/%s", r.Host, existingCode),
				"short_code":   existingCode,
			}
			web.Respond(w, response, http.StatusOK)
			return
		}

		// Generate simple short code
		shortCode := generateShortCode()

		if err := store.Store(r.Context(), shortCode, req.LongURL); err != nil {
			web.Respond(w, map[string]string{"error": "failed to store URL"}, http.StatusInternalServerError)
			return
		}

		// Track domain metrics
		if domain := extractDomain(req.LongURL); domain != "" {
			store.IncrementDomain(r.Context(), domain)
		}

		response := map[string]interface{}{
			"original_url": req.LongURL,
			"short_url":    fmt.Sprintf("http://%s/%s", r.Host, shortCode),
			"short_code":   shortCode,
		}
		web.Respond(w, response, http.StatusCreated)
	}
}
