package shortbus_test

import (
	"testing"

	"github.com/Avyukth/url-shortener-go/business/domain/shortbus"
)

func TestShort_Exists(t *testing.T) {
	var short shortbus.Short
	if short.LongURL != "" {
		t.Errorf("expected empty string, got %s", short.LongURL)
	}
}

func TestShort_HasShortCode(t *testing.T) {
	// This test will fail because ShortCode field doesn't exist yet
	var short shortbus.Short
	if short.ShortCode != "" {
		t.Errorf("expected empty string, got %s", short.ShortCode)
	}
}
