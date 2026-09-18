package db

import (
	"database/sql"
	_ "embed"
	"fmt"
	"log/slog"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

//go:embed schema.sql
var schema string

func Initialize() error {
	const db_path = "frosting.NEVER_SHARE.sqlite3"

	slog.Info("opening database", "path", db_path)

	DB, err := sql.Open("sqlite3", db_path)
	if err != nil {
		return fmt.Errorf("opening handle: %w", err)
	}

	if err := DB.Ping(); err != nil {
		DB.Close()
		return fmt.Errorf("pinging database: %w", err)
	}

	slog.Info("applying database schema")
	if _, err := DB.Exec(schema); err != nil {
		DB.Close()
		return fmt.Errorf("executing schema: %w", err)
	}

	slog.Info("database initialized")
	return nil
}
