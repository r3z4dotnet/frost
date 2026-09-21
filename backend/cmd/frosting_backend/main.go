// Package main is the entry point for the backend service, responsible for
// initializing the database connection, background bot routines, and HTTP API server.
package main

import (
	"log/slog"
	"os"

	"tangled.org/sillyrez.tngl.sh/frosting/backend/internal/api"
	"tangled.org/sillyrez.tngl.sh/frosting/backend/internal/bot"
	"tangled.org/sillyrez.tngl.sh/frosting/backend/internal/db"
)

func main() {
	// Initialize the persistent database.
	if err := db.Init(); err != nil {
		slog.Error("failed to initialize database", "error", err)
		os.Exit(1)
	}

	// Start the background bot routines.
	if err := bot.Start(); err != nil {
		slog.Error("failed to start background bot routines", "error", err)
		os.Exit(1)
	}

	// Start the API server.
	if err := api.Start(); err != nil {
		slog.Error("failed to start api server", "error", err)
		os.Exit(1)
	}
}
