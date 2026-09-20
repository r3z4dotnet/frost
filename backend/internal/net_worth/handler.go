package net_worth

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"tangled.org/sillyrez.tngl.sh/frosting/backend/internal/db"
)

type BotNetWorth struct {
	RecordedAt    time.Time `db:"recorded_at" json:"recorded_at"`
	TotalNetWorth int64     `db:"total_net_worth" json:"total_net_worth"`
}

func Handler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	slog.InfoContext(ctx, "getting bot id for net worth request")
	vars := mux.Vars(r)
	botID := vars["id"]

	if botID == "" {
		slog.WarnContext(ctx, "missing id parameter")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "missing id parameter"})
		return
	}

	slog.InfoContext(ctx, "querying database", "bot_id", botID)
	query := `
		SELECT recorded_at, net_worth
		FROM bots_net_worths
		WHERE bot_id = ?
		ORDER BY id DESC
		LIMIT 1;
	`

	var botNetWorth BotNetWorth
	err := db.DB.QueryRowContext(ctx, query, botID).Scan(
		&botNetWorth.RecordedAt,
		&botNetWorth.TotalNetWorth,
	)

	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		if errors.Is(err, sql.ErrNoRows) {
			slog.WarnContext(ctx, "no net worth record found", "bot_id", botID)
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "bot net worth not found"})
			return
		}

		slog.ErrorContext(ctx, "failed to query bot net worth", "err", err)
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "database query error"})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(botNetWorth); err != nil {
		slog.ErrorContext(ctx, "failed to encode response", "err", err)
	}
}
