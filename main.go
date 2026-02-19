package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/kchernyshov/mcptg/internal/auth"
	"github.com/kchernyshov/mcptg/internal/config"
	mcpserver "github.com/kchernyshov/mcptg/internal/mcp"
	"github.com/kchernyshov/mcptg/internal/telegram"
	"github.com/mark3labs/mcp-go/server"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "auth" {
		if err := runAuth(); err != nil {
			fmt.Fprintf(os.Stderr, "auth error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if err := runServe(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func runAuth() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	client := telegram.NewClient(cfg)
	return auth.RunAuth(ctx, client)
}

func runServe() error {
	// In serve mode, log to stderr so stdout stays clean for MCP stdio.
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})))

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	client := telegram.NewClient(cfg)

	slog.Info("starting mcptg", "session", cfg.SessionPath())

	return client.Run(ctx, func(ctx context.Context) error {
		// Verify we're authenticated
		user, err := client.Self(ctx)
		if err != nil {
			return fmt.Errorf("not authenticated, run 'mcptg auth' first: %w", err)
		}
		slog.Info("authenticated", "user", user.FirstName+" "+user.LastName, "id", user.ID)

		// Create and start MCP server
		s := mcpserver.NewServer(client)

		slog.Info("starting MCP server on stdio")
		return server.ServeStdio(s)
	})
}
