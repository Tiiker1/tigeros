package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/Tiiker1/tigeros/internal/api"
	"github.com/Tiiker1/tigeros/internal/auth"
	"github.com/Tiiker1/tigeros/internal/config"
	"github.com/Tiiker1/tigeros/internal/id"
	"github.com/Tiiker1/tigeros/internal/logging"
	"github.com/Tiiker1/tigeros/internal/runtime/docker"
	"github.com/Tiiker1/tigeros/internal/store"
	"github.com/Tiiker1/tigeros/internal/store/sqlite"
	versionpkg "github.com/Tiiker1/tigeros/internal/version"
)

var version = "dev"

func main() {
	os.Exit(run())
}

func run() int {
	cfg, err := config.Load()
	if err != nil {
		// Use basic logger before config is validated.
		slog.New(slog.NewJSONHandler(os.Stdout, nil)).Error("config error", "error", err)
		return 2
	}
	log := logging.New(cfg.LogLevel)
	if version != "" {
		versionpkg.Version = version
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	st, err := sqlite.New(ctx, cfg.DBPath)
	if err != nil {
		log.Error("database open failed", "error", err)
		return 1
	}
	defer st.Close()

	rt := docker.New("docker", cfg.DockerHost)
	if err := rt.EnsureNetwork(ctx); err != nil {
		log.Error("docker network setup failed", "error", err)
		return 1
	}

	if err := ensureInitialAdmin(ctx, st, cfg, log); err != nil {
		log.Error("initial admin setup failed", "error", err)
		return 1
	}

	authSvc := auth.NewService(st, cfg.SecureCookies)
	apiServer := api.New(api.Config{
		Store:   st,
		Auth:    authSvc,
		Runtime: rt,
		WebDir:  cfg.WebDir,
		Logger:  log,
	})

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           apiServer.Router(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("tigeros-api listening", "addr", cfg.Addr, "tls", cfg.TLSEnabled())
		var err error
		if cfg.TLSEnabled() {
			err = srv.ListenAndServeTLS(cfg.TLSCert, cfg.TLSKey)
		} else {
			err = srv.ListenAndServe()
		}
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case <-ctx.Done():
		log.Info("shutdown signal received")
	case err := <-errCh:
		if err != nil {
			log.Error("server error", "error", err)
			return 1
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("graceful shutdown failed", "error", err)
		return 1
	}
	log.Info("shutdown complete")
	return 0
}

func ensureInitialAdmin(ctx context.Context, st store.Store, cfg config.Config, log *slog.Logger) error {
	if cfg.InitialAdminEmail == "" {
		return nil
	}
	count, err := st.CountUsers(ctx)
	if err != nil {
		return err
	}
	if count > 0 {
		log.Info("initial admin skipped; users already exist")
		return nil
	}
	hash, err := auth.HashPassword(cfg.InitialAdminPass)
	if err != nil {
		return err
	}
	u := store.User{
		ID:           id.New(),
		Email:        strings.ToLower(strings.TrimSpace(cfg.InitialAdminEmail)),
		PasswordHash: hash,
		Role:         store.RoleAdmin,
		CreatedAt:    time.Now().UTC(),
	}
	if err := st.CreateUser(ctx, u); err != nil {
		if errors.Is(err, store.ErrAlreadyExists) {
			return nil
		}
		return err
	}
	log.Info("initial admin created", "email", u.Email)
	return nil
}
