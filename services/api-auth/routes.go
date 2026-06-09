package main

import (
	"encoding/json"
	"net/http"
	"time"
)

var startTime = time.Now()

func registerRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":  "ok",
			"service": "api-auth",
			"uptime":  time.Since(startTime).String(),
		})
	})

	// Add your auth routes here
}
