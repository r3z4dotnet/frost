// Package db manages the SQLite database connection, and applies the schema.
package db

import (
	"database/sql"
	_ "embed"
	"fmt"
	"log/slog"

	_ "github.com/mattn/go-sqlite3"
)

// DB is the global database connection pool.
var DB *sql.DB

//go:embed schema.sql
var schema string

// Init opens the SQLite database file, verifies the connection,
// and applies the initial schema migrations.
func Init() error {
	// Opening database
	slog.Info("opening database")
	var err error
	if DB, err = sql.Open("sqlite3", "frosting.sqlite3"); err != nil {
		return fmt.Errorf("opening database: %w", err)
	}

	// Verifying database connection
	slog.Info("verifying database connection")
	if err := DB.Ping(); err != nil {
		DB.Close()
		return fmt.Errorf("verifying database connection: %w", err)
	}

	// Executing database schema
	slog.Info("executing database schema")
	if _, err := DB.Exec(schema); err != nil {
		DB.Close()
		return fmt.Errorf("executing database schema: %w", err)
	}

	slog.Info("successfully  initialized database")
	return nil
}
