package logger

import (
	"log/slog"
	"os"
)

// Logger defines the logging contract for the entire application.
// Everything depends on this interface, not on any concrete implementation.
// This is the core of testable, swappable Go architecture.
type Logger interface {
	Info(msg string, args ...any)
	Error(msg string, args ...any)
	Warn(msg string, args ...any)
}

// SlogLogger is our concrete implementation backed by stdlib slog.
type SlogLogger struct {
	logger *slog.Logger
}

// New creates a production-ready structured logger.
// In "production" env we use JSON (machine-readable).
// In development we use text (human-readable).
func New(env string) *SlogLogger {
	var handler slog.Handler

	opts := &slog.HandlerOptions{
		Level: slog.LevelInfo, // Default level
	}

	if env == "production" {
		handler = slog.NewJSONHandler(os.Stdout, opts)
	} else {
		handler = slog.NewTextHandler(os.Stdout, opts)
	}

	return &SlogLogger{
		logger: slog.New(handler),
	}
}

// These three methods make *SlogLogger satisfy the Logger interface.
func (l *SlogLogger) Info(msg string, args ...any) {
	l.logger.Info(msg, args...)
}

func (l *SlogLogger) Error(msg string, args ...any) {
	l.logger.Error(msg, args...)
}

func (l *SlogLogger) Warn(msg string, args ...any) {
	l.logger.Warn(msg, args...)
}
