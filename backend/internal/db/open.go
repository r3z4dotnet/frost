package db

import (
	"database/sql"
	_ "embed"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

//go:embed schema.sql
var schema string

func Open() (err error) {
	DB, err = sql.Open("sqlite3", "frosting.NEVER_SHARE.sqlite3")
	if err != nil {
		return err
	}

	_, err = DB.Exec(schema)
	return err
}
