package web

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRespond(t *testing.T) {
	tests := []struct {
		name       string
		data       interface{}
		statusCode int
		wantError  bool
	}{
		{
			name:       "valid response with data",
			data:       map[string]string{"message": "hello"},
			statusCode: http.StatusOK,
			wantError:  false,
		},
		{
			name:       "valid response with nil data",
			data:       nil,
			statusCode: http.StatusNoContent,
			wantError:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()

			err := Respond(w, tt.data, tt.statusCode)

			if (err != nil) != tt.wantError {
				t.Errorf("Respond() error = %v, wantError %v", err, tt.wantError)
			}

			if w.Code != tt.statusCode {
				t.Errorf("Respond() status = %v, want %v", w.Code, tt.statusCode)
			}

			if w.Header().Get("Content-Type") != "application/json" {
				t.Errorf("Respond() Content-Type = %v, want application/json", w.Header().Get("Content-Type"))
			}
		})
	}
}
