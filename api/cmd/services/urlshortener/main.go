package main

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/Avyukth/url-shortener-go/foundation/logger"
	"github.com/Avyukth/url-shortener-go/foundation/web"
	"github.com/Avyukth/url-shortener-go/internal/middleware"
	"github.com/Avyukth/url-shortener-go/internal/storage"
)

var build = "develop"

func main() {
	log := logger.New("URLSHORTENER", slog.LevelInfo)

	if err := run(log); err != nil {
		log.Error("startup", "error", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	// Configuration
	host := "0.0.0.0:3000"
	if envHost := os.Getenv("HOST"); envHost != "" {
		host = envHost
	}

	// Storage setup
	store := storage.NewMemoryStore()

	// HTTP Server setup
	mux := http.NewServeMux()

	// Apply global middleware
	handler := middleware.PanicRecovery(log)(web.RequestLogger(log)(mux))

	// Static routes first (to avoid conflicts with wildcard)

	// Health endpoint
	mux.HandleFunc("/v1/health", func(w http.ResponseWriter, r *http.Request) {
		health := map[string]interface{}{
			"status": "ok",
			"build":  build,
		}
		web.Respond(w, health, http.StatusOK)
	})

	// OpenAPI spec endpoint
	mux.HandleFunc("/openapi.yaml", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./api/openapi.yaml")
	})

	// Swagger UI docs endpoint
	mux.HandleFunc("/docs", func(w http.ResponseWriter, r *http.Request) {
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
	})

	// Basic info endpoint (before wildcard)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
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
			"service":     "URL Shortener",
			"version":     build,
			"status":      "running",
			"docs":        "/docs",
			"openapi":     "/openapi.yaml",
		}
		web.Respond(w, info, http.StatusOK)
	})

	// Metrics endpoint - top 3 domains
	mux.HandleFunc("/v1/metrics", func(w http.ResponseWriter, r *http.Request) {
		domains, err := store.GetTopDomains(r.Context(), 3)
		if err != nil {
			web.Respond(w, map[string]string{"error": "failed to get metrics"}, http.StatusInternalServerError)
			return
		}
		web.Respond(w, domains, http.StatusOK)
	})

	// URL shortening endpoint
	shortenHandler := middleware.RequestSizeLimit(1024)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			LongURL string `json:"long_url"`
		}

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			web.Respond(w, map[string]string{"error": "invalid JSON"}, http.StatusBadRequest)
			return
		}

		// Validate URL
		if err := middleware.ValidateURL(req.LongURL); err != nil {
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
	}))
	mux.Handle("POST /v1/shorten", shortenHandler)

	// Start server
	log.Info("startup", "status", "initializing", "host", host)

	server := &http.Server{
		Addr:    host,
		Handler: handler,
	}

	log.Info("startup", "status", "api router started", "host", host)

	if err := server.ListenAndServe(); err != nil {
		return fmt.Errorf("server error: %w", err)
	}

	return nil
}

// generateShortCode creates a simple 6-character short code
func generateShortCode() string {
	const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	result := make([]byte, 6)
	for i := range result {
		result[i] = chars[rand.Intn(len(chars))]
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
	if strings.HasPrefix(domain, "www.") {
		domain = domain[4:]
	}
	return domain
}