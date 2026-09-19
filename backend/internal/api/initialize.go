package api

import (
	"log/slog"

	"github.com/gorilla/mux"
)

func Initialize() error {
	slog.Info("creating player")
	r := mux.NewRouter()

	return nil
}
