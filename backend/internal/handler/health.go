package handler

import (
	"airtitip/internal/repository"
	"encoding/json"
	"net/http"
	"time"
)

// HealthHandler returns the health check response
func HealthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status": "ok",
		"service": "airtitip-api",
		"timestamp": time.Now().Format(time.RFC3339),
	})
}
