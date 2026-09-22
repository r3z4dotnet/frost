package main

import (
	"log/slog"
	"os"

	"tangled.org/sillyrez.tngl.sh/frosting/backend/internal/api"
	"tangled.org/sillyrez.tngl.sh/frosting/backend/internal/bot"
	"tangled.org/sillyrez.tngl.sh/frosting/backend/internal/db"
)

func main() {
	// Opening database
	if err := db.Open(); err != nil {
		slog.Error("opening database", "err", err)
		os.Exit(1)
	}

	// Initializing bot
	if err := bot.Init(); err != nil {
		slog.Error("initializing bot", "err", err)
		os.Exit(1)
	}

	// Starting api server
	if err := api.Start(); err != nil {
		slog.Error("starting api server", "err", err)
		os.Exit(1)
	}
}
