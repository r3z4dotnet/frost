package api

import (
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
)

func Start() error {
	// Creating api router
	router := mux.NewRouter()

	// Adding api routes
	router.HandleFunc("/api/bot/{id}/net-worth", handleNetWorthAPI).Methods("GET")

	// Serving api router
	if err := http.ListenAndServe(":4565", router); err != nil {
		return fmt.Errorf("serving api: %w", err)
	}

	return nil
}
