// Package db is the package handling the database.
package db

import (
	"database/sql"

	_ "github.com/mattn/go-sqlite3"
)

// DB is the database variable.
var DB *sql.DB

// InitDB initializes the database of type sqlite3 and calls on the createTables function.
func InitDB() {
	var err error
	DB, err = sql.Open("sqlite3", "api.db")

	if err != nil {
		panic(err)
	}

	DB.SetMaxOpenConns(10)
	DB.SetMaxIdleConns(5)

	createTables()
}

// createTables initializes the three tables used; Users(ID, Email, Password), Events(ID, Name, Description, Location, Date, UserId), and Registrations(ID, EventId, UserId).
func createTables() {
	createSubjectsTable := `
	CREATE TABLE IF NOT EXISTS subjects (
		id INTEGER PRIMARY KEY,
		name TEXT NOT NULL UNIQUE,
		acronym TEXT NOT NULL,
		prerequisite INTEGER,
		credit INTEGER NOT NULL,
		FOREIGN KEY(prerequisite) REFERENCES subjects(id)
	)
	`

	_, err := DB.Exec(createSubjectsTable)
	if err != nil {
		panic("Could not create subjects table")
	}
}
