package handler

import (
	"net/http"

	"github.com/zuhaib-amjad/taskmaster/internal/config"
	"github.com/zuhaib-amjad/taskmaster/internal/logger"
)

// response is a generic map for JSON responses.
// type response map[string]string

// Health returns an http.HandlerFunc — this pattern is called a handler factory.
// It lets us inject dependencies (like config) into handlers cleanly.
func Health(cfg *config.Config, log logger.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log.Info("health check", "method", r.Method, "path", r.URL.Path)
		err := writeJSON(
			w, http.StatusOK, response{
				"status":  "ok",
				"env":     cfg.Env,
				"message": "everything is fine, no need to worry",
			})
		if err != nil {
			log.Error("Failed to write response", "error", err)
		}
	}
}

// writeJSON is a helper — sets headers and encodes the payload as JSON.
// Private helper, used across handlers. We'll move this to a shared package later.
// func writeJSON(w http.ResponseWriter, status int, logger logger.Logger, data any) {
// 	w.Header().Set("Content-Type", "application/json")
// 	w.WriteHeader(status)
// 	err := json.NewEncoder(w).Encode(data)
// 	if err != nil {
// 		// In a real app, we'd log this error and potentially return an error response.
// 		logger.Error("failed to write JSON response", "error", err)
// 	}
// }
