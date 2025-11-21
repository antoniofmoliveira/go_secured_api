package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func createServer() *http.Server {
	mux := http.NewServeMux()

	mux.HandleFunc("/register", recoverMiddleware(loggingMiddleware(register)))
	mux.HandleFunc("/login", recoverMiddleware(loggingMiddleware(login)))
	mux.HandleFunc("/logout", apllyMiddleWares(logout))
	mux.HandleFunc("/protected", apllyMiddleWares(protected))
	mux.HandleFunc("/panic", recoverMiddleware(loggingMiddleware(panic)))
	mux.HandleFunc("/slow", recoverMiddleware(loggingMiddleware(slow)))

	return &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}
}

func runServer(ctx context.Context, server *http.Server, shutdowTimeout time.Duration) error {
	serverError := make(chan error, 1)
	go func() {
		slog.Info("Starting server")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			serverError <- err
		}
		close(serverError)
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	select {
	case <-ctx.Done():
		slog.Info("Shutting down server")
		return ctx.Err()
	case <-stop:
		slog.Info("Shutting down signal received")
		ctx, cancel := context.WithTimeout(context.Background(), shutdowTimeout)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			slog.Error("Failed to shutdown server", "Error", err)
			if closeErr := server.Close(); closeErr != nil {
				slog.Error("Failed to close server", "Error", closeErr)
				return errors.Join(err, closeErr)
			}
			return err
		}
	case err := <-serverError:
		slog.Error("Server error", "Error", err)
		return err
	}

	slog.Info("Server stopped gracefully")
	return nil
}
