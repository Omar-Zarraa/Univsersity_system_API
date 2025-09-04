package models

import (
	"github.com/Omar-Zarraa/Uni_enrollment_API/db"
)

type Student struct {
	Id           int64  `binding:"required"`
	Fname        string `binding:"required"`
	Mname        string
	Lname        string `binding:"required"`
	CumGPA       float64
	SemGPA       float64
	Credits      int64  `binding:"required"`
	Password     string `binding:"required"`
	CoursesTaken []int64
}

type CourseTaken struct {
	StudentID int64 `binding:"required"`
	CourseID  int64 `binding:"required"`
}

func GetStudents() ([]Student, error) {
	studentsQuery := "SELECT * FROM students"
	coursesQuery := "SELECT * FROM coursestaken WHERE studentID = ?"

	cQuery, err := db.DB.Prepare(coursesQuery)
	if err != nil {
		return nil, err
	}

	rowsS, err := db.DB.Query(studentsQuery)
	if err != nil {
		return nil, err
	}
	defer rowsS.Close()

	var students = []Student{}

	for rowsS.Next() {
		var student Student
		err = rowsS.Scan(&student.Id, &student.Fname, &student.Mname, &student.Lname, &student.CumGPA, &student.SemGPA, &student.Credits, &student.Password)
		if err != nil {
			return nil, err
		}

		rowsC, err := cQuery.Query(student.Id)
		if err != nil {
			return nil, err
		}
		defer rowsC.Close()

		for rowsC.Next() {
			var courseTaken CourseTaken
			err = rowsC.Scan(&courseTaken.StudentID, &courseTaken.CourseID)
			if err != nil {
				return nil, err
			}

			student.CoursesTaken = append(student.CoursesTaken, courseTaken.CourseID)
		}

		students = append(students, student)
	}

	if err = rowsS.Err(); err != nil {
		return nil, err
	}

	return students, nil
}

func (st *Student) AddStudent() error {
	studentsQuery := "INSERT INTO students (id,fname,mname,lname,cumgpa,semgpa,credits,password) VALUES (?,?,?,?,?,?,?,?)"
	coursesQuery := "INSERT INTO coursestaken (studentID, courseID) VALUES (?,?)"

	cQuery, err := db.DB.Prepare(coursesQuery)
	if err != nil {
		return err
	}
	defer cQuery.Close()

	sQuery, err := db.DB.Prepare(studentsQuery)
	if err != nil {
		return err
	}
	defer sQuery.Close()

	result, err := sQuery.Exec(st.Id, st.Fname, st.Mname, st.Lname, st.CumGPA, st.SemGPA, st.Credits, st.Password)
	if err != nil {
		return err
	}

	if st.CoursesTaken != nil {
		for _, id := range st.CoursesTaken {
			_, err = cQuery.Exec(st.Id, id)
			if err != nil {
				return err
			}
		}
	}

	_, err = result.LastInsertId()
	return err
}
