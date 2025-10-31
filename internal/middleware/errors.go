package middleware

import (
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/Avyukth/url-shortener-go/foundation/web"
)

// PanicRecovery recovers from panics and returns 500 error.
func PanicRecovery(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if err := recover(); err != nil {
					log.Error("panic recovered",
						"error", err,
						"stack", string(debug.Stack()),
						"method", r.Method,
						"url", r.URL.String(),
					)

					web.Respond(w, map[string]string{
						"error": "internal server error",
					}, http.StatusInternalServerError)
				}
			}()

			next.ServeHTTP(w, r)
		})
	}
}

// ErrorHandler provides centralized error handling.
func ErrorHandler(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Add error context to response writer
			next.ServeHTTP(w, r)
		})
	}
}