package api

import (
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"tangled.org/sillyrez.tngl.sh/frosting/backend/internal/core"
)

func handleNetWorthAPI(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Getting bot id from request
	vars := mux.Vars(r)
	botIDStr := vars["id"]
	botID, err := strconv.Atoi(botIDStr)
	if err != nil {
		slog.WarnContext(ctx, "missing id parameter", "err", err)
		core.WriteError(w, "bot id must be a valid integer in correct format", http.StatusBadRequest)
		return
	}

	// Fetching net worth
	netWorth, err := core.FetchNetWorth(ctx, botID)
	if err != nil {
		slog.ErrorContext(ctx, "failed to fetch net worth", "err", err)
		core.WriteError(w, "internal server error", http.StatusInternalServerError)
		return
	}

	// writing response
	if err := core.WriteSuccess(w, netWorth); err != nil {
		slog.ErrorContext(ctx, "failed to encode response", "err", err)
		core.WriteError(w, "internal server error", http.StatusInternalServerError)
	}
}
