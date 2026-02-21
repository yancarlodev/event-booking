package db

import (
	"database/sql"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func InitDB() {
	var err error
	DB, err = sql.Open("sqlite3", "api.db")
	if err != nil {
		panic("failed to init db")
	}

	DB.SetMaxOpenConns(10)
	DB.SetMaxIdleConns(5)

	createTables()
}

func createTables() {
	usersTable := `
	CREATE TABLE IF NOT EXISTS users (
	    id INTEGER PRIMARY KEY AUTOINCREMENT,
	    email TEXT NOT NULL UNIQUE,
	    password TEXT NOT NULL
	)
	`

	_, err := DB.Exec(usersTable)
	if err != nil {
		panic("could not create users table")
	}

	eventsTable := `
	CREATE TABLE IF NOT EXISTS events (
	    id INTEGER PRIMARY KEY AUTOINCREMENT,
	    name TEXT NOT NULL,
	    description TEXT NOT NULL,
	    location TEXT NOT NULL,
	    dateTime DATETIME NOT NULL,
	    userId INTEGER,
	    FOREIGN KEY(userId) REFERENCES users(id)
	)
	`

	_, err = DB.Exec(eventsTable)
	if err != nil {
		panic("could not create events table")
	}

	registrationsTable := `
	CREATE TABLE IF NOT EXISTS registrations (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		userId INTEGER,
		eventId INTEGER,
		FOREIGN KEY (userId) REFERENCES users(id),
		FOREIGN KEY (eventId) REFERENCES events(id)
	)
	`

	_, err = DB.Exec(registrationsTable)
	if err != nil {
		panic("could not create registrations table")
	}
}
