package models

import (
	"github.com/Omar-Zarraa/Uni_enrollment_API/db"
)

type Student struct {
	Id       int64  `binding:"required"`
	Fname    string `binding:"required"`
	Mname    string
	Lname    string `binding:"required"`
	CumGPA   float64
	SemGPA   float64
	Credits  int64  `binding:"required"`
	Password string `binding:"required"`
}

func GetStudents() ([]Student, error) {
	query := "SELECT * FROM students"

	rows, err := db.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var students = []Student{}

	for rows.Next() {
		var student Student
		err = rows.Scan(&student.Id, &student.Fname, &student.Mname, &student.Lname, &student.CumGPA, &student.SemGPA, &student.Credits, &student.Password)
		if err != nil {
			return nil, err
		}
		students = append(students, student)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return students, nil
}

func (st *Student) AddStudent() error {
	query := "INSERT INTO students (id,fname,mname,lname,cumgpa,semgpa,credits,password) VALUES (?,?,?,?,?,?,?,?)"

	pQuery, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer pQuery.Close()

	result, err := pQuery.Exec(st.Id, st.Fname, st.Mname, st.Lname, st.CumGPA, st.SemGPA, st.Credits, st.Password)
	if err != nil {
		return err
	}

	_, err = result.LastInsertId()
	return err
}
