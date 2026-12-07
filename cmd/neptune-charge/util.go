package main

import (
	"crypto/rand"
	"encoding/hex"
	"time"
)

// timeNow is a seam for consistent year-month terms.
func timeNow() time.Time { return time.Now() }

// randomID returns a short random identifier for local records.
func randomID() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// firstNonEmpty returns the first non-empty string.
func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
