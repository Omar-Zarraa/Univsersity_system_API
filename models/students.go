package models

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/Omar-Zarraa/University_system_API/db"
	"github.com/Omar-Zarraa/University_system_API/utils"
)

// Student is the main struct used to define the structure of the students' information.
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

// Marks is used as the struct that defines the structure of the marks information in the data base.
type Marks struct {
	StudentID  int64 `binding:"required"`
	SubjectID  int64 `binding:"required"`
	Activities int64
	FirstQuiz  int64
	Mid        int64
	SecondQuiz int64
	Final      int64
	SumOfMarks int64
}

// BindMarks is used as the structure of the updated marks information structure sent when updating a student's marks.
type BindMarks struct {
	Activities int64
	FirstQuiz  int64
	Mid        int64
	SecondQuiz int64
	Final      int64
}

// TempMarks is used to handle NULL errors when retrieving student information from the data base.
type TempMarks struct {
	StudentID  int64 `binding:"required"`
	SubjectID  int64 `binding:"required"`
	Activities sql.NullInt64
	FirstQuiz  sql.NullInt64
	Mid        sql.NullInt64
	SecondQuiz sql.NullInt64
	Final      sql.NullInt64
	SumOfMarks sql.NullInt64
}

// UpdateStudent sets the structure of the data sent when updating a student's information.
type UpdateStudent struct {
	CumGPA       float64 `binding:"required"`
	SemGPA       float64 `binding:"required"`
	Credits      int64   `binding:"required"`
	CoursesTaken []int64 `binding:"required"`
}

// User is used as the structure of the data sent when logging in as a student.
type User struct {
	StudentID int64  `binding:"required"`
	Password  string `binding:"required"`
}

// GetStudents uses two SELECT queries to fetch all student information in the data base and returns it as a list.
func GetStudents() ([]Student, error) {
	studentsQuery := "SELECT * FROM students"
	coursesQuery := "SELECT subjectid FROM marks WHERE studentid = ?"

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
			var courseTaken Marks
			err = rowsC.Scan(&courseTaken.SubjectID)
			if err != nil {
				return nil, err
			}

			student.CoursesTaken = append(student.CoursesTaken, courseTaken.SubjectID)
		}

		students = append(students, student)
	}

	if err = rowsS.Err(); err != nil {
		return nil, err
	}

	return students, nil
}

// AddStudent uses two INSERT queries and the student information of the Student that called it
// to insert it into the data base.
func (st *Student) AddStudent() error {
	studentsQuery := "INSERT INTO students (id,fname,mname,lname,cumgpa,semgpa,credits,password) VALUES (?,?,?,?,?,?,?,?)"
	coursesQuery := "INSERT INTO marks (studentid, subjectid) VALUES (?,?)"

	if st.CoursesTaken != nil {
		for _, id := range st.CoursesTaken {
			_, err := GetSubjectByID(id)
			if err != nil {
				return err
			}
		}
	}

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

	hashedPassword, err := utils.HashPassword(st.Password)
	if err != nil {
		return err
	}

	result, err := sQuery.Exec(st.Id, st.Fname, st.Mname, st.Lname, st.CumGPA, st.SemGPA, st.Credits, hashedPassword)
	if err != nil {
		return err
	}

	if st.CoursesTaken != nil {
		for _, id := range st.CoursesTaken {
			_, err = cQuery.Exec(st.Id, id)
			if err != nil {
				fmt.Println(err.Error())
				return err
			}
		}
	}

	_, err = result.LastInsertId()
	return err
}

// GetStudentByID uses two SELECT queries and the 'id' parameter to fetch the student information matching that id.
func GetStudentByID(id int64) (*Student, error) {
	studentQuery := "SELECT * FROM students WHERE id = ?"
	coursesQuery := "SELECT subjectid FROM marks WHERE studentid = ?"

	pQuery, err := db.DB.Prepare(coursesQuery)
	if err != nil {

		return nil, err
	}

	row := db.DB.QueryRow(studentQuery, id)
	var student Student
	err = row.Scan(&student.Id, &student.Fname, &student.Mname, &student.Lname, &student.CumGPA, &student.SemGPA, &student.Credits, &student.Password)
	if err != nil {
		return nil, err
	}

	rows, err := pQuery.Query(student.Id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	if rows != nil {
		for rows.Next() {
			var courseTaken Marks
			err = rows.Scan(&courseTaken.SubjectID)
			if err != nil {
				return nil, err
			}
			student.CoursesTaken = append(student.CoursesTaken, courseTaken.SubjectID)
		}
	}

	return &student, nil
}

// UpdateStudent uses an UPDATE and an INSERT query to update the student information of the Student that called it.
func (st Student) UpdateStudent() error {
	updateQuery := `
	UPDATE students 
	SET cumgpa = ?, semgpa = ?, credits = ?
	WHERE id = ?
	`
	insertQuery := "INSERT INTO marks (studentid,courseid) VALUES (?,?)"

	uQuery, err := db.DB.Prepare(updateQuery)
	if err != nil {
		return err
	}
	defer uQuery.Close()

	iQuery, err := db.DB.Prepare(insertQuery)
	if err != nil {
		return nil
	}
	defer iQuery.Close()

	_, err = uQuery.Exec(st.CumGPA, st.SemGPA, st.Credits, st.Id)
	if err != nil {
		return err
	}

	if st.CoursesTaken != nil {
		for _, id := range st.CoursesTaken {
			_, err = iQuery.Exec(st.Id, id)
			if err != nil {
				return err
			}
		}
	}

	return nil

}

// ValidateStudent uses a SELECT query to validate the existence and the password of the User that called it.
func (st *User) ValidateStudent() error {
	query := "SELECT password FROM students WHERE id =?"
	row := db.DB.QueryRow(query, st.StudentID)

	var retrievedPass string
	err := row.Scan(&retrievedPass)
	if err != nil {
		return errors.New("Invalid credentials")
	}

	if !utils.CheckPasswordHash(st.Password, retrievedPass) {
		return errors.New("Invalid credentials")
	}

	return nil
}

// Enroll uses an INSERT query to enroll the student in the Section provided in the 'se' parameter.
func (st *Student) Enroll(se Section) error {
	query := "INSERT INTO enrolledin(studentid,subjectid,sectionnum,labsectionnum) VALUES (?,?,?,?)"
	pQuery, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer pQuery.Close()

	result, err := pQuery.Exec(st.Id, se.SubjectID, se.SectionNum, se.LabSectionNum)
	if err != nil {
		return err
	}

	_, err = result.LastInsertId()
	if err != nil {
		return err
	}

	err = se.UpdateSectionSeats(false)
	return err
}

// GetEnrolledSections uses a SELECT query to fetch all the enrolled sections of the Student that called it.
func (st Student) GetEnrolledSections() ([]Section, error) {
	query := "SELECT subjectid,sectionnum,labsectionnum FROM enrolledin WHERE studentid = ?"
	rows, err := db.DB.Query(query, st.Id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sections = []Section{}

	for rows.Next() {
		var section Section
		err = rows.Scan(&section.SubjectID, &section.SectionNum, &section.LabSectionNum)
		if err != nil {
			return nil, err
		}
		sections = append(sections, section)
	}

	return sections, nil
}

// Withdraw uses a DELETE query to remove the Student that called it from the Section provided in the 'se' parameter.
func (st *Student) Withdraw(se Section) error {
	query := "DELETE FROM enrolledin WHERE studentid = ? AND subjectid = ? AND sectionnum = ? AND labsectionnum = ?"
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	_, err = stmt.Exec(st.Id, se.SubjectID, se.SectionNum, se.LabSectionNum)
	if err != nil {
		return err
	}

	err = se.UpdateSectionSeats(true)
	return err
}

// SaveSections uses an INSERT query to create the 'marks' table rows for the subjects that the Student
// that called it enrolled in.
func (st *Student) SaveSections(subjects map[*Subject]bool) error {
	query := "INSERT INTO marks (studentid,subjectid) VALUES (?,?)"
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}

	for subject := range subjects {
		_, err := stmt.Exec(st.Id, subject.Id)
		if err != nil {
			return err
		}
	}

	return nil
}

// GetAllMarks fetches all the marks information of the Student that called it and returns it as a list.
func (st *Student) GetAllMarks() ([]Marks, error) {
	query := "SELECT * FROM marks WHERE studentid = ?"

	rows, err := db.DB.Query(query, st.Id)
	if err != nil {

		return nil, err
	}
	defer rows.Close()

	var marks []Marks

	for rows.Next() {
		var temp TempMarks
		err = rows.Scan(&temp.StudentID, &temp.SubjectID, &temp.Activities, &temp.FirstQuiz, &temp.Mid, &temp.SecondQuiz, &temp.Final, &temp.SumOfMarks)
		if err != nil {
			fmt.Println(err.Error())
			return nil, err
		}

		var mark = Marks{
			StudentID:  temp.StudentID,
			SubjectID:  temp.SubjectID,
			Activities: temp.Activities.Int64,
			FirstQuiz:  temp.FirstQuiz.Int64,
			Mid:        temp.Mid.Int64,
			SecondQuiz: temp.SecondQuiz.Int64,
			Final:      temp.Final.Int64,
			SumOfMarks: temp.SumOfMarks.Int64,
		}
		marks = append(marks, mark)
	}

	return marks, nil
}

// GetSubjectMarks uses a SELECT query to fetch all the marks of the Student who called it for the Subject
// provided in the 'su' parameter.
func (st *Student) GetSubjectMarks(su Subject) (Marks, error) {
	query := "SELECT * FROM marks WHERE studentid = ? AND subjectid = ?"
	row := db.DB.QueryRow(query, st.Id, su.Id)

	var temp TempMarks
	err := row.Scan(&temp.StudentID, &temp.SubjectID, &temp.Activities, &temp.FirstQuiz, &temp.Mid, &temp.SecondQuiz, &temp.Final, &temp.SumOfMarks)
	var mark = Marks{
		StudentID:  temp.StudentID,
		SubjectID:  temp.SubjectID,
		Activities: temp.Activities.Int64,
		FirstQuiz:  temp.FirstQuiz.Int64,
		Mid:        temp.Mid.Int64,
		SecondQuiz: temp.SecondQuiz.Int64,
		Final:      temp.Final.Int64,
		SumOfMarks: temp.SumOfMarks.Int64,
	}

	return mark, err
}

// UpdateSubjectMarks uses an UPDATE query to update the marks of the Student that called it for the subject
// provided in the 'su' parameter with the information provided in the 'newMarks' parameter.
func (st *Student) UpdateSubjectMarks(su Subject, newMarks Marks) error {
	initialQuery := `
		UPDATE marks
		SET activities = ?, firstquiz = ?, mid = ?, secondquiz = ?, final = ?, sumofmarks = ?
		WHERE studentid = ? AND subjectid = ?
	`

	stmt, err := db.DB.Prepare(initialQuery)
	if err != nil {
		return err
	}
	defer stmt.Close()

	marks, err := st.GetSubjectMarks(su)
	if err != nil {
		return err
	}

	var sumofmarks int64 = (marks.Activities +
		marks.FirstQuiz +
		marks.Mid +
		marks.SecondQuiz +
		marks.Final +
		marks.SumOfMarks +
		newMarks.Activities +
		newMarks.FirstQuiz +
		newMarks.Mid +
		newMarks.SecondQuiz +
		newMarks.Final)

	_, err = stmt.Exec(
		newMarks.Activities,
		newMarks.FirstQuiz,
		newMarks.Mid,
		newMarks.SecondQuiz,
		newMarks.Final,
		sumofmarks,
		st.Id,
		su.Id)

	return err
}

// Drop uses a DELETE query to delete the marks information of the Student that called it for the subject
// provided in the 'su' parameter.
func (st *Student) Drop(su Subject) error {
	query := "DELETE FROM marks WHERE studentid = ? AND subjectid = ?"

	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	_, err = stmt.Exec(st.Id, su.Id)
	return err
}
