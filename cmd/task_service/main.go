package main

import (
	"context"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/mizmorr/task_system/internal/app"
	"github.com/mizmorr/task_system/internal/app/config"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx := context.Background()

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(ctx)

	defer cancel()

	var programLevel = new(slog.LevelVar)

	programLevel.Set(parseLogLevel(cfg.LogLevel))

	handler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: programLevel,
	})
	log := slog.New(handler)

	app := app.NewApp(cfg, log)

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	errCh := make(chan error)
	go func() {
		if err := app.Run(ctx); err != nil {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		log.Error("Application error", "error", err)
		return err
	case sig := <-sigCh:
		log.Info("Received signal, shutting down", "signal", sig)
		cancel()
		// ждём завершения app.Run
		if err := <-errCh; err != nil {
			return err
		}
	}
	return nil
}

func parseLogLevel(s string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
