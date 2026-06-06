package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/jackc/pgx/v5"

	"github.com/cps/cvforge/internal/config"
	"github.com/cps/cvforge/internal/database"
	"github.com/cps/cvforge/pkg/password"
)

func main() {
	// Seed uses the same config/database code as the API so local setup and
	// production setup stay consistent.
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	cfg, err := config.Load()
	if err != nil {
		logger.Error("load config", "error", err)
		os.Exit(1)
	}

	ctx := context.Background()
	pool, err := database.NewPool(ctx, cfg.Database.URL)
	if err != nil {
		logger.Error("connect database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	// Run all seed operations in one transaction. If any seed step fails, the
	// database remains unchanged instead of being partially seeded.
	tx, err := pool.Begin(ctx)
	if err != nil {
		logger.Error("begin transaction", "error", err)
		os.Exit(1)
	}
	defer tx.Rollback(ctx)

	if err := seedTemplates(ctx, tx); err != nil {
		logger.Error("seed templates", "error", err)
		os.Exit(1)
	}
	if err := seedDemoUser(ctx, tx); err != nil {
		logger.Error("seed demo user", "error", err)
		os.Exit(1)
	}
	if err := tx.Commit(ctx); err != nil {
		logger.Error("commit seed", "error", err)
		os.Exit(1)
	}

	logger.Info("seed completed")
}

// seedTemplates inserts the default CV templates used by the MVP. ON CONFLICT
// makes the seed idempotent, so running it multiple times is safe.
func seedTemplates(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, `
INSERT INTO templates (code, name, description, preview_image_url, supported_colors, is_active)
VALUES
    ('modern-01', 'Modern', 'Modern CV layout for tech roles', '/templates/modern-01.png', '["blue", "green", "purple", "black"]'::jsonb, true),
    ('classic-01', 'Classic', 'Classic CV layout for traditional roles', '/templates/classic-01.png', '["black", "blue"]'::jsonb, true),
    ('minimal-01', 'Minimal', 'Minimal CV layout for focused content', '/templates/minimal-01.png', '["black", "gray", "blue"]'::jsonb, true),
    ('developer-01', 'Developer', 'Developer-focused CV layout with project emphasis', '/templates/developer-01.png', '["blue", "green", "orange"]'::jsonb, true)
ON CONFLICT (code) DO UPDATE SET
    name = EXCLUDED.name,
    description = EXCLUDED.description,
    preview_image_url = EXCLUDED.preview_image_url,
    supported_colors = EXCLUDED.supported_colors,
    is_active = EXCLUDED.is_active,
    updated_at = NOW()`)
	return err
}

// seedDemoUser creates a predictable account for local development. The
// password is hashed at runtime so the database never stores a plain password.
func seedDemoUser(ctx context.Context, tx pgx.Tx) error {
	demoPassword := os.Getenv("SEED_DEMO_PASSWORD")
	if demoPassword == "" {
		return nil
	}
	hashed, err := password.Hash(demoPassword)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
INSERT INTO users (email, password_hash, full_name)
VALUES ('demo@cvforge.dev', $1, 'Demo User')
ON CONFLICT (email) DO UPDATE SET
    full_name = EXCLUDED.full_name,
    updated_at = NOW()`, hashed)
	return err
}
