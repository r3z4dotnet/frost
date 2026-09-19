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
	slog.Info("opening database")
	DB, err := sql.Open("sqlite3", "frosting.sqlite3")
	if err != nil {
		return fmt.Errorf("opening database: %w", err)
	}

	slog.Info("pinging database")
	if err := DB.Ping(); err != nil {
		DB.Close()
		return fmt.Errorf("pinging database: %w", err)
	}

	slog.Info("executing database schema")
	if _, err := DB.Exec(schema); err != nil {
		DB.Close()
		return fmt.Errorf("executing database schema: %w", err)
	}

	slog.Info("database initialized")
	return nil
}
