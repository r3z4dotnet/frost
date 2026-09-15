package main

import (
	"log/slog"
	"os"

	"tangled.org/sillyrez.tngl.sh/frosting/backend/internal/db"
)

func main() {
	err := db.Initialize()
	if err != nil {
		slog.Info("Error while initializing db", "err", err)
		os.Exit(1)
	}

	
}
