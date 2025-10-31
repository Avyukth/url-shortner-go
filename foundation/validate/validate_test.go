package validate

import (
	"strings"
	"testing"
)

func TestURL(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		wantErr error
	}{
		{
			name:    "valid http url",
			url:     "http://example.com",
			wantErr: nil,
		},
		{
			name:    "valid https url",
			url:     "https://example.com/path",
			wantErr: nil,
		},
		{
			name:    "invalid url - no scheme",
			url:     "example.com",
			wantErr: ErrUnsupportedScheme,
		},
		{
			name:    "invalid url - empty",
			url:     "",
			wantErr: ErrInvalidURL,
		},
		{
			name:    "invalid url - whitespace only",
			url:     "   ",
			wantErr: ErrInvalidURL,
		},
		{
			name:    "invalid url - too long",
			url:     "https://example.com/" + strings.Repeat("a", MaxURLLength),
			wantErr: ErrURLTooLong,
		},
		{
			name:    "invalid url - unsupported scheme",
			url:     "ftp://example.com",
			wantErr: ErrUnsupportedScheme,
		},
		{
			name:    "invalid url - no host",
			url:     "https://",
			wantErr: ErrInvalidURL,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := URL(tt.url)
			if err != tt.wantErr {
				t.Errorf("URL() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
