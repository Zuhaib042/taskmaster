package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"fmt"

	"github.com/zuhaib-amjad/taskmaster/internal/config"
	"github.com/zuhaib-amjad/taskmaster/internal/logger"
	"github.com/zuhaib-amjad/taskmaster/internal/server"
	"github.com/zuhaib-amjad/taskmaster/internal/apperror"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		var appErr *apperror.AppError
		fmt.Printf("appError printing: %v\n", appErr) // Debug print to see the contents of appErr

		if errors.As(err, &appErr) {
			fmt.Printf("This error is of type AppError: %s (status code: %d)\n", appErr.Message, appErr.StatusCode)
		} else {
		fmt.Printf("Error loading config: %v\n", err)
		}
    os.Exit(1)
	}
	
	log := logger.New(cfg.Env) // Create a logger based on the environment
	server := server.New(cfg, log)

	// Run server in a goroutine so it doesn't block signal handling
	// (first peek at goroutines — Lesson 7 goes deep on this)
	go func () {
		if err := server.Start(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("Error starting server", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1) // Block main goroutine until we get a shutdown signal (Lesson 7 will cover this)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM) // Listen for interrupt signals (Ctrl+C)
	<-quit // blocks here until a signal is received

	ctx, cancel := context.WithTimeout(context.Background(), 5 * time.Second)
	defer cancel() // Ensure we cancel the context to free resources

	if err := server.Shutdown(ctx); err != nil {
		log.Error("Error shutting down server", "error", err)
	}

	log.Info("Server gracefully stopped")
}
