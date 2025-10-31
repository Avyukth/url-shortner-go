package main

import (
	"testing"
)

func TestGenerateShortCode(t *testing.T) {
	code := generateShortCode()

	if len(code) != 6 {
		t.Errorf("expected short code length 6, got %d", len(code))
	}

	if code == "" {
		t.Error("expected non-empty short code")
	}
}
