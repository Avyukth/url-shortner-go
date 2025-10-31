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

	// Basic info endpoint
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		info := map[string]interface{}{
			"service": "URL Shortener",
			"version": build,
			"status":  "running",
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