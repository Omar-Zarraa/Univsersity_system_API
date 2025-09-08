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

	_, err = DB.Exec("PRAGMA foreign_keys = ON")
	if err != nil {
		panic("Failed to enable foreign key constraints")
	}

	DB.SetMaxOpenConns(10)
	DB.SetMaxIdleConns(5)

	createTables()
}

// createTables initializes the three tables used; Users(ID, Email, Password), Events(ID, Name, Description, Location, Date, UserId), and Registrations(ID, EventId, UserId).
func createTables() {
	createSubjectsTable := `
	CREATE TABLE IF NOT EXISTS subjects (
		id INTEGER PRIMARY KEY UNIQUE,
		name TEXT NOT NULL UNIQUE,
		acronym TEXT NOT NULL,
		credit INTEGER NOT NULL
	)
	`

	_, err := DB.Exec(createSubjectsTable)
	if err != nil {
		panic("Could not create subjects table")
	}

	createPrerequisitesTable := `
	CREATE TABLE IF NOT EXISTS prereqs (
		subjectID INTEGER NOT NULL,
		prereqID INTEGER NOT NULL,
		PRIMARY KEY(subjectID,prereqID),
		FOREIGN KEY(subjectID) REFERENCES subjects(id),
		FOREIGN KEY(prereqID) REFERENCES subjects(id)
	)
	`

	_, err = DB.Exec(createPrerequisitesTable)
	if err != nil {
		panic("Could not create prerequisites table")
	}

	createStudentsTable := `
	CREATE TABLE IF NOT EXISTS students (
		id INTEGER PRIMARY KEY,
		fname TEXT NOT NULL,
		mname TEXT,
		lname TEXT NOT NULL,
		cumgpa FLOAT,
		semgpa FLOAT,
		credits INTEGER NOT NULL,
		password TEXT NOT NULL
	)
	`

	_, err = DB.Exec(createStudentsTable)
	if err != nil {
		panic("Could not create students table")
	}

	// createCoursesTakenTable := `
	// CREATE TABLE IF NOT EXISTS coursestaken (
	// 	studentID INTEGER NOT NULL,
	// 	courseID INTEGER NOT NULL,
	// 	PRIMARY KEY(studentID,courseID),
	// 	FOREIGN KEY(studentID) REFERENCES students(id),
	// 	FOREIGN KEY(courseID) REFERENCES subjects(id)
	// )
	// `

	// _, err = DB.Exec(createCoursesTakenTable)
	// if err != nil {
	// 	panic("Could not create courses taken table")
	// }

	createAdminsTable := `
	CREATE TABLE IF NOT EXISTS admins(
		id INTEGER PRIMARY KEY,
		password TEXT NOT NULL
	)
	`

	_, err = DB.Exec(createAdminsTable)
	if err != nil {
		panic("Could not create courses taken table")
	}

	createSeatsTable := `
	CREATE TABLE IF NOT EXISTS sections (
		subjectid INTEGER NOT NULL,
		classroom TEXT,
		day INTEGER NOT NULL,
		period INTEGER NOT NULL,
		professor TEXT,
		numofseats INTEGER,
		sectionnum  INT NOT NULL,
		labsectionnum INT NOT NULL,
		PRIMARY KEY(subjectid,sectionnum,labsectionnum),
		FOREIGN KEY(subjectid) REFERENCES subjects(id)
	)
	`

	_, err = DB.Exec(createSeatsTable)
	if err != nil {
		panic("Could not create sections table")
	}

	createEnrolledInTable := `
	CREATE TABLE IF NOT EXISTS enrolledin (
		studentid INTEGER NOT NULL,
		subjectid INTEGER NOT NULL,
		sectionnum INTEGER NOT NULL,
		labsectionnum INTEGER NOT NULL,
		FOREIGN KEY(studentid) REFERENCES students(id),
		FOREIGN KEY(subjectid,sectionnum,labsectionnum) REFERENCES sections(subjectid,sectionnum,labsectionnum)
	)
	`

	_, err = DB.Exec(createEnrolledInTable)
	if err != nil {
		panic("Could not create enrolledin table")
	}

	createMarksTable := `
	CREATE TABLE IF NOT EXISTS marks (
		studentid INTEGER NOT NULL,
		subjectid INTEGER NOT NULL,
		activities INTEGER,
		firstquiz INTEGER,
		mid INTEGER,
		secondquiz INTEGER,
		final INTEGER,
		sumofmarks INTEGER,
		PRIMARY KEY(studentid,subjectid),
		FOREIGN KEY(studentid) REFERENCES students(id),
		FOREIGN KEY(subjectid) REFERENCES subjects(id)
	)
	`

	_, err = DB.Exec(createMarksTable)
	if err != nil {
		panic("Could not create marks table")
	}
}
