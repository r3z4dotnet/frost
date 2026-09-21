package core

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"tangled.org/sillyrez.tngl.sh/frosting/backend/internal/db"
)

type netWorthRecord struct {
	RecordedAt    time.Time `db:"recorded_at" json:"recorded_at"`
	TotalNetWorth int64     `db:"total_net_worth" json:"total_net_worth"`
}

func FetchNetWorth(ctx context.Context, botID int) (netWorthRecord, error) {
	query := `
		SELECT recorded_at, total_net_worth
		FROM bots_net_worths
		WHERE bot_id = ?
		ORDER BY id DESC
		LIMIT 1;
	`

	var record netWorthRecord
	err := db.DB.QueryRowContext(ctx, query, botID).Scan(
		&record.RecordedAt,
		&record.TotalNetWorth,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return netWorthRecord{}, err
		}
		return netWorthRecord{}, fmt.Errorf("failed to fetch net worth for bot %d: %w", botID, err)
	}

	return record, nil
}
