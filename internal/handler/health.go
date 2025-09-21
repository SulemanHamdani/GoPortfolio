package handler

import (
    "encoding/json"
    "net/http"
    "time"
)

type HealthHandler struct {
    start time.Time
}

func NewHealthHandler() *HealthHandler {
    return &HealthHandler{start: time.Now()}
}

// Liveness godoc
// @Summary      Liveness
// @Tags         health
// @Produce      json
// @Success      200 {object} map[string]interface{}
// @Router       /health [get]
func (h *HealthHandler) Liveness(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    _ = json.NewEncoder(w).Encode(map[string]any{
        "status":   "ok",
        "timestamp": time.Now().UTC().Format(time.RFC3339),
        "uptime":    time.Since(h.start).String(),
    })
}
