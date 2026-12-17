// Command api runs the TigerOS control plane API.
package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Tiiker1/tigeros/internal/api"
	"github.com/Tiiker1/tigeros/internal/config"
	"github.com/Tiiker1/tigeros/internal/database"
	"github.com/Tiiker1/tigeros/internal/logging"
	"github.com/Tiiker1/tigeros/internal/version"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	logger, err := logging.New(cfg.LogLevel, "tigeros-api", os.Stdout)
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := db.Close(); closeErr != nil {
			logger.Warn("failed to close database", "error", closeErr)
		}
	}()

	if err := database.MigrateUp(ctx, db); err != nil {
		return fmt.Errorf("migrate database: %w", err)
	}

	handler := api.Handler(logger, db, version.String())
	server := api.NewServer(logger, cfg.APIAddr, handler)

	serveErr := make(chan error, 1)
	go func() {
		logger.Info("api listening", "addr", cfg.APIAddr, "version", version.String())
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serveErr <- fmt.Errorf("listen and serve: %w", err)
			return
		}
		serveErr <- nil
	}()

	select {
	case err := <-serveErr:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		logger.Info("api shutdown requested")
		if err := server.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown api: %w", err)
		}
		if err := <-serveErr; err != nil {
			return err
		}
		logger.Info("api stopped")
		return nil
	}
}
