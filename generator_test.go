package main

import (
	"strings"
	"testing"
)

func TestGenerateHex_32bytes(t *testing.T) {
	result, err := GenerateHex(32)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 64 {
		t.Errorf("expected 64 chars, got %d", len(result))
	}
}

func TestGenerateHex_16bytes(t *testing.T) {
	result, err := GenerateHex(16)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 32 {
		t.Errorf("expected 32 chars, got %d", len(result))
	}
}

func TestGenerateAPIKey(t *testing.T) {
	prefix := "sk_live_"
	result, err := GenerateAPIKey(prefix, 32)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.HasPrefix(result, prefix) {
		t.Errorf("expected prefix %q, got %q", prefix, result)
	}
	expectedLen := len(prefix) + 32*2
	if len(result) != expectedLen {
		t.Errorf("expected length %d, got %d", expectedLen, len(result))
	}
}

func TestGenerateHex_randomness(t *testing.T) {
	a, err := GenerateHex(32)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	b, err := GenerateHex(32)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if a == b {
		t.Error("two consecutive calls returned the same value")
	}
}

func TestGenerateHex_zeroBytes(t *testing.T) {
	_, err := GenerateHex(0)
	if err == nil {
		t.Error("expected error for nBytes=0, got nil")
	}
}
