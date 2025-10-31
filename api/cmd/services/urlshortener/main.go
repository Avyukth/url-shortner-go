package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/Avyukth/url-shortener-go/foundation/logger"
	"github.com/Avyukth/url-shortener-go/foundation/web"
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

	// HTTP Server setup
	mux := http.NewServeMux()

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

	// Basic info endpoint
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		info := map[string]interface{}{
			"service":     "URL Shortener",
			"version":     build,
			"status":      "running",
			"docs":        "/docs",
			"openapi":     "/openapi.yaml",
		}
		web.Respond(w, info, http.StatusOK)
	})

	// Start server
	log.Info("startup", "status", "initializing", "host", host)

	server := &http.Server{
		Addr:    host,
		Handler: mux,
	}

	log.Info("startup", "status", "api router started", "host", host)

	if err := server.ListenAndServe(); err != nil {
		return fmt.Errorf("server error: %w", err)
	}

	return nil
}