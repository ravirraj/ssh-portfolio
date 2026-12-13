package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/ravirraj/tui-portfolio/internal/config"
	"github.com/ravirraj/tui-portfolio/internal/portfolio"
	"github.com/ravirraj/tui-portfolio/internal/server"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))

	config.LoadDotEnv(".env")

	cfg, err := config.LoadFromEnv()
	if err != nil {
		logger.Error("configuration error", "err", err)
		os.Exit(1)
	}

	data, err := portfolio.Load()
	if err != nil {
		logger.Error("portfolio data validation failed", "err", err)
		os.Exit(1)
	}

	srv, err := server.New(cfg, data, logger)
	if err != nil {
		logger.Error("failed to initialize SSH server", "err", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	logger.Info("starting SSH portfolio server",
		"address", cfg.Address(),
		"host_key_fingerprint", srv.HostKeyFingerprint(),
		"max_connections", cfg.MaxConnections,
		"max_sessions", cfg.MaxSessions,
		"idle_timeout", cfg.IdleTimeout,
		"max_session_duration", cfg.MaxSessionDuration,
	)

	if err := srv.Serve(ctx); err != nil {
		logger.Error("SSH server exited with error", "err", err)
		os.Exit(1)
	}

	logger.Info("SSH server stopped cleanly")
}
