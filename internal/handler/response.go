package handler

import (
	"encoding/json"
	"net/http"
	"fmt"

	"github.com/zuhaib-amjad/taskmaster/internal/apperror"
	"github.com/zuhaib-amjad/taskmaster/internal/logger"
)

type response map[string]interface{}

// writeJSON now returns an error — callers decide what to do with it.
// The logger is on the Handler struct now (we'll refactor to that next lesson).

func writeJSON(w http.ResponseWriter, status int, data any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		return fmt.Errorf("failed to write JSON response: %w", err)
	}
	return nil
}

// writeError converts an AppError into a structured JSON error response.
// This is what clients receive when something goes wrong.
func writeError(w http.ResponseWriter, log logger.Logger, err error) {
	appError := apperror.FromError(err) // Convert to AppError (handles both AppError and generic errors)
	if appError.Err != nil {
		log.Error("Handling Error", "status", appError.StatusCode, "Error:", appError.Err)
	}

	_ = writeJSON(w, appError.StatusCode, response{
		"error": appError.Message,
		"status": appError.StatusCode,
	})
}