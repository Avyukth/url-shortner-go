package shortbus_test

import (
	"testing"

	"github.com/Avyukth/url-shortener-go/business/domain/shortbus"
)

func TestShort_Exists(t *testing.T) {
	// This test will fail because Short doesn't exist yet
	var short shortbus.Short
	if short.LongURL != "" {
		t.Errorf("expected empty string, got %s", short.LongURL)
	}
}