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

	"github.com/cps/cvforge/internal/audit"
	"github.com/cps/cvforge/internal/config"
	"github.com/cps/cvforge/internal/database"
	db "github.com/cps/cvforge/internal/database/db"
	"github.com/cps/cvforge/internal/domain/aireview"
	"github.com/cps/cvforge/internal/domain/auth"
	"github.com/cps/cvforge/internal/domain/cv"
	"github.com/cps/cvforge/internal/domain/template"
	"github.com/cps/cvforge/internal/server"
	"github.com/cps/cvforge/internal/validation"
	"github.com/cps/cvforge/pkg/ai"
)

func main() {
	// slog is Go's standard structured logger. Keeping it in main makes it easy
	// to pass the same logger to future modules without creating globals.
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	// Auto-load .env if it exists so `go run ./cmd/api` works out of the box.
	// Real environment variables always take precedence.
	if err := config.LoadEnv(".env"); err != nil {
		logger.Info("no .env file loaded", "reason", err.Error())
	}

	// Load all runtime configuration from environment variables. This keeps
	// secrets and environment-specific values out of source code.
	cfg, err := config.Load()
	if err != nil {
		logger.Error("load config", "error", err)
		os.Exit(1)
	}

	// The API depends on PostgreSQL even for startup. Ping happens inside
	// NewPool, so a wrong DATABASE_URL fails fast instead of failing on request.
	ctx := context.Background()
	pool, err := database.NewPool(ctx, cfg.Database.URL)
	if err != nil {
		logger.Error("connect database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	queries := db.New(pool)
	auditWriter := audit.NewRepository(queries)
	validator := validation.New()

	authHandler := auth.NewHandler(
		auth.NewService(auth.NewRepository(queries), cfg.JWT),
		validator,
	)
	cvRepo := cv.NewRepository(queries, pool)
	cvService := cv.NewService(cvRepo)
	cvHandler := cv.NewHandler(cvService, validator)
	templateHandler := template.NewHandler(template.NewService(template.NewRepository(queries)))
	aiHandler := aireview.NewHandler(
		aireview.NewService(aireview.NewRepository(queries), cvService, ai.NewMockProvider(), cfg.AI),
		validator,
	)

	// Router registration is centralized in internal/server. Feature modules attach
	// their route groups here while the server lifecycle stays in one place.
	router := server.NewRouter(cfg, auditWriter, logger)
	router.Mount("/api/v1/auth", authHandler.Routes(cfg.JWT.AccessSecret))
	router.Mount("/api/v1/cvs", cvHandler.PrivateRoutes(cfg.JWT.AccessSecret))
	router.Mount("/api/v1/public", cvHandler.PublicRoutes())
	router.Mount("/api/v1/templates", templateHandler.Routes())
	aiHandler.RegisterRoutes(router, cfg.JWT.AccessSecret)

	// Log every registered route so curl 404s can be diagnosed quickly.
	server.LogRegisteredRoutes(logger, router)

	api := server.New(server.Dependencies{
		Config: cfg,
		Logger: logger,
		Router: router,
	})

	// Start the server in a goroutine so the main goroutine can listen for OS
	// signals and perform graceful shutdown.
	errCh := make(chan error, 1)
	go func() {
		logger.Info("api listening", "port", cfg.App.Port)
		errCh <- api.Start()
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	// Wait until either the server fails or the process receives SIGINT/SIGTERM.
	select {
	case sig := <-sigCh:
		logger.Info("shutdown requested", "signal", sig.String())
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server stopped", "error", err)
			os.Exit(1)
		}
	}

	// Graceful shutdown gives in-flight requests a short window to finish before
	// the process exits.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := api.Shutdown(shutdownCtx); err != nil {
		logger.Error("shutdown failed", "error", err)
		os.Exit(1)
	}
}
