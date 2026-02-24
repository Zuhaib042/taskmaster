package server

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/zuhaib-amjad/taskmaster/internal/config"
	"github.com/zuhaib-amjad/taskmaster/internal/handler"
	"github.com/zuhaib-amjad/taskmaster/internal/logger"
)

// Server wraps the HTTP server and its dependencies.
// This struct is how Go does what OOP does with classes.
type Server struct {
	httpServer *http.Server
	cfg        *config.Config
	log        logger.Logger // ← depends on the INTERFACE, not the concrete type
}

// New creates a configured Server. Convention: constructors are named New.
func New(cfg *config.Config, logger logger.Logger) *Server {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", handler.Health(cfg, logger))
	mux.HandleFunc("/ping", handler.Ping(cfg, logger))
	mux.HandleFunc("/version", handler.Version(cfg, logger))

	return &Server{
		httpServer: &http.Server{
			Addr:    fmt.Sprintf(":%d", cfg.Port),
			Handler: mux,
			ReadTimeout:  cfg.ReadTimeout,
			WriteTimeout: cfg.WriteTimeout, 
			IdleTimeout:  cfg.IdleTimeout,
		},
		cfg: cfg,
		log: logger,
	}
}

// Start runs the HTTP server.
func (s *Server) Start() error {
	s.log.Info("server starting",
		"addr", fmt.Sprintf(":%d", s.cfg.Port),
		"env", s.cfg.Env,
		"version", s.cfg.Version,
		"time", time.Now().Format(time.RFC1123),
	)

	return s.httpServer.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	s.log.Info("server shutting down", "time", time.Now().Format(time.RFC1123))
	return s.httpServer.Shutdown(ctx)
}
