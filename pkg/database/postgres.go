package database

import (
	"database/sql"
	"os"
)

var db *sql.DB

func DB() *sql.DB {
	if db != nil {
		return db
	}

	connectDb := os.Getenv("DATABASE_URL")
	if connectDb == "" {
		panic("DATABASE_URL is not set!")
	}

	var err error
	db, err = sql.Open("postgres", connectDb)
	if err != nil {
		panic(err)
	}

	return db

}

// mime types, HEADERS - json , proxy
