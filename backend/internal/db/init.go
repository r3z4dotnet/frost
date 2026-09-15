package db

import (
	"database/sql"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func Open() (err error) {
	DB, err = sql.Open("sqlite3", "frosting.NEVER_SHARE.sqlite3")
	if err != nil {
		return err
	}

	_, err = DB.Exec(`CREATE TABLE IF NOT EXISTS projects (
		id                     INTEGER PRIMARY KEY AUTOINCREMENT,
		name                   TEXT    NOT NULL
		git_repo_ssh_link      TEXT    NOT NULL,
		git_branch             TEXT    NOT NULL DEFAULT 'main',
		private_repo_deploy_key TEXT   NOT NULL DEFAULT '',
		last_sha               TEXT    NOT NULL DEFAULT '',
		container_id           TEXT    NOT NULL DEFAULT ''
	)`)
	return err
}
