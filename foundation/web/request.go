package web

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// Decode reads JSON from the request body and decodes it into the value pointed to by v.
func Decode(r *http.Request, v any) error {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		return fmt.Errorf("unable to decode json: %w", err)
	}
	return nil
}
