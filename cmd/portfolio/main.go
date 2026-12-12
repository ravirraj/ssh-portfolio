package main

import (
	"bufio"
	"context"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/ravirraj/tui-portfolio/internal/config"
	"github.com/ravirraj/tui-portfolio/internal/portfolio"
	"github.com/ravirraj/tui-portfolio/internal/server"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))

	loadDotEnv(".env")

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

// loadDotEnv loads key=value pairs from path if it exists, without overriding
// variables already set in the process environment.
func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)
		if len(val) >= 2 && ((val[0] == '"' && val[len(val)-1] == '"') || (val[0] == '\'' && val[len(val)-1] == '\'')) {
			val = val[1 : len(val)-1]
		}
		if key != "" && os.Getenv(key) == "" {
			_ = os.Setenv(key, val)
		}
	}
}
