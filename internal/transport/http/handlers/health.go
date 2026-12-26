package handlers

import (
	"encoding/json"
	"net/http"
	"os"
	"time"
)

func Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"status": "ok", "version": os.Getenv("APP_VERSION"),
		"ts": time.Now().UTC().Format(time.RFC3339),
	})
}
