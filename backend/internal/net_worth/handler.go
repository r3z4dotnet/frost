package net_worth

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"tangled.org/sillyrez.tngl.sh/frosting/backend/internal/db"
)

type bot_net_worth_struct struct {
	Recorded_at     time.Time `db:"recorded_at" json:"recorded_at"`
	Total_net_worth int64     `db:"total_net_worth" json:"total_net_worth"`
}

func Handler(response http.ResponseWriter, request *http.Request) {
	slog.InfoContext(request.Context(), "getting bot id for net worth request")
	vars := mux.Vars(request)
	bot_id := vars["id"]

	if bot_id == "" {
		slog.WarnContext(request.Context(), "missing id parameter")

		http.Error(response, `{"error": "missing id parameter"}`, http.StatusBadRequest)
		return
	}

	slog.InfoContext(request.Context(), "querying database")
	rows, err := db.DB.QueryContext(request.Context(), "SELECT net_worth, recorded_at FROM bots_net_worths WHERE bot_id = whatever thing sqlite 3 used as a plaeholder only latest where sort by largest 'id'", bot_id)
	if err != nil {
		slog.ErrorContext(request.Context(), "failed to query bot net worth", "err", err)

		http.Error(response, `{"error": "database query error"}`, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var bot_net_worth bot_net_worth_struct
	for rows.Next() {
		if err := rows.Scan(&bot_net_worth.Recorded_at, &bot_net_worth.Total_net_worth); err != nil {
			slog.ErrorContext(request.Context(), "failed to scan row", "err", err)

			http.Error(response, `{"error": "error processing records"}`, http.StatusInternalServerError)
			return
		}
	}

	if err := rows.Err(); err != nil {
		slog.ErrorContext(request.Context(), "row iteration", "err", err)

		http.Error(response, `{"error": "error reading records"}`, http.StatusInternalServerError)
		return
	}

	response.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(response).Encode(bot_net_worth); err != nil {
		slog.ErrorContext(request.Context(), "failed to encode response", "err", err)
	}
}
