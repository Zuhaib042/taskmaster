package handler

import (
	"net/http"

	"github.com/zuhaib-amjad/taskmaster/internal/config"
	"github.com/zuhaib-amjad/taskmaster/internal/logger"
)

func Version(cfg *config.Config, log logger.Logger) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {
		log.Info("version handler called", "method", r.Method, "path", r.URL.Path)
		err := writeJSON(
			w, http.StatusOK, response{
				"status":  "ok",
				"env":     cfg.Env,
				"version": cfg.Version,
			},
		)
		if err != nil {
			log.Error("Failed to write response", "error", err)
		}
	}
}
