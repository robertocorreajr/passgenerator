package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

// GenerateHex returns a hex-encoded string of nBytes random bytes.
// Returns an error if nBytes <= 0.
func GenerateHex(nBytes int) (string, error) {
	if nBytes <= 0 {
		return "", fmt.Errorf("nBytes must be greater than 0")
	}
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// GenerateAPIKey returns the prefix concatenated with a hex-encoded
// string of nBytes random bytes.
func GenerateAPIKey(prefix string, nBytes int) (string, error) {
	h, err := GenerateHex(nBytes)
	if err != nil {
		return "", err
	}
	return prefix + h, nil
}
