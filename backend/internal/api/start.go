package api

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/gorilla/mux"
)

func Start() error {
	// Creating api router
	slog.Info("creating api router")
	router := mux.NewRouter()

	// Adding api routes
	slog.Info("adding api routes")
	router.HandleFunc("/api/bot/{id}/net-worth", net_worth.Handler).Methods("GET")
	
	// Serving api router
	slog.Info("serving api router")
	if err := http.ListenAndServe(":4565", router); err != nil {
		return fmt.Errorf("serving api: %w", err)
	}

	return nil
}
