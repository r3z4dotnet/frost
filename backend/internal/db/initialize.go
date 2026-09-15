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

const dbPath = "frosting.NEVER_SHARE.sqlite3"

func Initialize() error {
	slog.Info("opening database", "path", dbPath)

	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return fmt.Errorf("opening handle: %w", err)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return fmt.Errorf("pinging database: %w", err)
	}

	slog.Info("applying database schema")
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return fmt.Errorf("executing schema: %w", err)
	}

	slog.Info("database initialized")

	DB = db
	return nil
}
