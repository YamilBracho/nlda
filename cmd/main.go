// ---------------------------------------------------------------------
// main.go
// Entry point for the Northwind MCP server application.
//
// Yamil Bracho
// 2026-Dic-01
// ---------------------------------------------------------------------
package main

import (
	"context"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"log/slog"
	"nlda/internal/bootstrap"
	"os"
)

// ----------------------------------------------------------------
// main
// ----------------------------------------------------------------
func main() {
	if err := run(); err != nil {
		slog.Error("NLDA terminated", "error", err)
		os.Exit(1)
	}
}

// ----------------------------------------------------------------
// bootstrap applications
// ----------------------------------------------------------------
func run() error {
	// ctx, stop := signal.NotifyContext(
	// 	context.Background(),
	// 	os.Interrupt,
	// )
	// defer stop()

	ctx := context.Background()

	// Createa DI container
	container, err := bootstrap.New(ctx)
	if err != nil {
		return err
	}

	// On exit, close and free resources
	defer func() {
		if err := container.Close(); err != nil {
			container.Logger.Error(
				"Error closing database",
				"error", err,
			)
		}
	}()

	// default logger is that defined in Di container
	slog.SetDefault(container.Logger)

	container.Logger.Info("NLDA started successfully.")

	container.Logger.Info(
		"Database connection established",
		"path", container.Config.DatabasePath,
	)

	// Start MCP server using STDIO transport.
	transport := &sdk.StdioTransport{}

	return container.Server.Run(ctx, transport)
}
