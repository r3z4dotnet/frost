package api

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/gorilla/mux"
	"tangled.org/sillyrez.tngl.sh/frosting/backend/internal/net_worth"
)

func Initialize() error {
	slog.Info("creating api router")
	router := mux.NewRouter()

	slog.Info("creating routes")
	router.HandleFunc("/api/bot/{id}/net-worth", net_worth.Handler).Methods("GET")

	slog.Info("serving api")
	if err := http.ListenAndServe(":4565", router); err != nil {
		return fmt.Errorf("serving api: %w", err)
	}

	return nil
}
