package main

import (
	"net/http"
	"time"
)

// handleHealth reports process liveness for container probes.
func (a *app) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":       "ok",
		"version":      version,
		"time":         time.Now().UTC().Format(time.RFC3339),
		"reservations": a.resv.count(),
	})
}
