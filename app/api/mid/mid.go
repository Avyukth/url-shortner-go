package mid

import (
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"github.com/Avyukth/url-shortener-go/foundation/web"
)

// Middleware type for chaining
type Middleware func(http.Handler) http.Handler

// PanicRecovery handles panics and returns a 500 error
func PanicRecovery(log *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if err := recover(); err != nil {
					log.Error("panic recovered", "error", err, "path", r.URL.Path)
					web.Respond(w, map[string]string{"error": "internal server error"}, http.StatusInternalServerError)
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}

// RequestSizeLimit limits the size of request bodies
func RequestSizeLimit(maxBytes int64) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
			next.ServeHTTP(w, r)
		})
	}
}

// ValidateURL validates that a URL is properly formatted and uses http/https
func ValidateURL(longURL string) error {
	if longURL == "" {
		return errors.New("long_url is required")
	}

	parsed, err := url.Parse(longURL)
	if err != nil {
		return errors.New("invalid URL format")
	}

	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return errors.New("URL must use http or https scheme")
	}

	if parsed.Host == "" {
		return errors.New("URL must have a valid host")
	}

	// Prevent localhost and private IPs for security
	host := strings.ToLower(parsed.Hostname())
	if host == "localhost" || host == "127.0.0.1" || strings.HasPrefix(host, "192.168.") ||
	   strings.HasPrefix(host, "10.") || strings.HasPrefix(host, "172.") {
		return errors.New("cannot shorten private/localhost URLs")
	}

	return nil
}