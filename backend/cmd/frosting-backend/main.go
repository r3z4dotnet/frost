package main

import (
	"log/slog"
	"os"

	"tangled.org/sillyrez.tngl.sh/frosting/backend/internal/db"
)

func main() {
	slog.Info("Open DB")
	err := db.Open()
	if err != nil {
		slog.Info("Err in DB", "err", err)
		os.Exit(1)
	}
}
