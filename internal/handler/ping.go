package handler

import (
	"net/http"

	"github.com/zuhaib-amjad/taskmaster/internal/config"
	"github.com/zuhaib-amjad/taskmaster/internal/logger"
	"github.com/zuhaib-amjad/taskmaster/internal/apperror"
)

func Ping(cfg *config.Config, log logger.Logger) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {
		log.Info("ping handler called", "method", r.Method, "path", r.URL.Path)
		if r.URL.Query().Get("fail") == "true" {
			writeError(w, log, apperror.BadRequest("You asked for this bad request"))
			return
		}


		err := writeJSON(
			w, http.StatusOK, response{
				"status":  "ok",
				"env":     cfg.Env,
				"message": "pong",
			},
		)
		if err != nil {
			log.Error("Failed to write response", "error", err)
		}
	}
}
