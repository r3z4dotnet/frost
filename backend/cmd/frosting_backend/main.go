package main

import (
	"log/slog"
	"os"

	"tangled.org/sillyrez.tngl.sh/frosting/backend/internal/bot"
	"tangled.org/sillyrez.tngl.sh/frosting/backend/internal/db"
)

func main() {
	if err := db.Initialize(); err != nil {
		slog.Info("initializing db", "err", err)
		os.Exit(1)
	}

	if err := bot.Initialize(); err != nil {
		slog.Info("initializing bot", "err", err)
		os.Exit(1)
	}
}
