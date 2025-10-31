package web

import (
	"encoding/json"
	"net/http"
)

// Respond converts data to JSON and sends it to the client.
func Respond(w http.ResponseWriter, data any, statusCode int) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if data != nil {
		return json.NewEncoder(w).Encode(data)
	}
	return nil
}
