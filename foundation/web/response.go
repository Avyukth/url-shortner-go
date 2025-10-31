package web

import (
	"encoding/json"
	"net/http"
)

// ErrorResponse represents the structure of an error response.
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
	Code    int    `json:"code"`
}

// RespondError sends an error response to the client.
func RespondError(w http.ResponseWriter, err error) {
	errorResp := ErrorResponse{
		Error:   err.Error(),
		Code:    http.StatusInternalServerError,
		Message: "An internal error occurred",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(errorResp.Code)
	json.NewEncoder(w).Encode(errorResp)
}

// RespondErrorWithCode sends an error response with a specific status code.
func RespondErrorWithCode(w http.ResponseWriter, err error, statusCode int, message string) {
	errorResp := ErrorResponse{
		Error:   err.Error(),
		Code:    statusCode,
		Message: message,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(errorResp)
}
