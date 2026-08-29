package database

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

func Init() error {
	var err error

	DB, err = sql.Open("sqlite", "app.db")
	if err != nil {
		return err
	}

	return DB.Ping()
}
