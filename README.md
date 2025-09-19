# Univeristy system API

This is an API project for a university system for students and enrollment. It covers data handling in data base using the [Sqlite3](https://pkg.go.dev/github.com/mattn/go-sqlite3) package and handles web requests using the [Gin web framework](https://gin-gonic.com/). It handles data for students, subjects, sections, and admins including inserting, retrieving, deleting, and updating said data.

## Table of contents

- [Goals](#goals)
- [Routes](#routes)
	- [Server routes](#server-routes)
	- [Admin routes](#admin-routes)
	- [Student routes](#student-routes)
- [Data structure](#data-structure)
	- [Student](#student)
	- [Subject](#subject)
	- [Admin](#admin)
- [Examples](#examples)
	- [Adding a subject](#adding-a-subject)
	- [Getting the marks of student](#getting-the-marks-of-a-student)
- [What I learned](#what-i-learned)

## Goals

This project is the first Go project I have done completely on my own. My main goal with it was to try my hand at creating an API on my own and to learn what more I need to learn about APIs in order to be able to make APIs I am proud of. I also wanted to learn more abt Go itself by creating a more challenging to project so I could use the language's functionalities more.

## Routes

### Server routes:

These routes require no authentication and can be requested by anyone on the server or the server itself:

- **POST:**
    - ***'/students/login':*** takes in a student's log in information and returns a status message and an authentication token if the login is successful.
    - ***'/admin':*** takes in the admin account information and returns a status message.
    - ***'/admin/login':*** takes in an admin's log in information and returns a status message and an authentication token if the login is successful.
- **GET:**
    - ***'/sections':*** returns all the sections in the database.
    - ***'/sections/:subjectid':*** returns the sections of the subject specified in the 'subjectid' parameter.
    - ***'/sections/:subjectid/:sectionnum/:labsectionnum':*** returns the section specified by the three parameters; 'subjectid','sectionnum', and 'labsectionnum'.

### Admin routes:

These routes require an admin authentication token given when logged in as an admin. They all start with ***'/admin'***:

- **POST:**
    - ***'/subjects':*** takes in the subject information and adds the subject into the database if it doesn't already exist, returns a status message and the subject information if the insertion is successful
    - ***'/students':*** takes in the student information and adds them to the database if they don't already exist, returns a status message and the student information if the insertion is successful
    - ***'/section':*** takes in a section's information and adds it to the database if it doesn't already exist and if its subject exists in the data base, returns a status message and the section information if the insertion is successful.
- **GET:**
    - ***'/subjects':*** returns a status message and all the subjects in the data base.
    - ***'/students':*** returns a status message and all the students in the database.
    - ***'/students/:id':*** returns a status message and the student specified by the 'id' parameter.
- **PUT:**
    - ***'/students/:id':*** takes in new student information and updates the student's information whose ID is specified by the 'id' parameter. Returns a status message.
    - ***'/section/:subjectid/:sectionnum/:labsectionnum':*** takes in new section information and updates the section's information that is specified by the parameters 'subjectid', 'sectionnum', and 'labsectionnum'. Returns a status message.
    - ***'/marks/:studentid/:subjectid':*** takes in new marks information and updates the marks for the student who's specified by the 'studentid' parameter for the subject that's specified by the 'subjectid' parameter. Returns a status message.
    - ***'/prereqs/:subjectid':*** takes in a list of subject IDs and adds these subjects as prerequisities for the subject that is specified by the 'subjectid' parameter. Returns a status message.
- **DELETE:**
    - ***'/subject/:subjectid'*** deletes the subject that's specified by the 'subjectid' parameter. Returns a status message.
    - ***'/section/:subjectid/:sectionnum/:labsectionnum':*** deletes the section that is specified by the parameters; 'subjectid', 'sectionnum' , and 'labsectionnum'. Returns a status message.

### Student routes

These routes require a student authentication token given when logging in as a student. They all start with ***'/enroll'***:

- **POST:**
    - ***'/sections':*** this saves the sections that the student has enrolled in previously, effectively creating their 'marks' table rows for the subjects they enrolled in. Returns a status message.
- **GET:**
    - ***'/marks':*** returns the marks for each subject a student has taken or is taking and a status message.
    - ***'/sections':*** returns all the sections a student is enrolled in, whether saved or not, and returns a status message.
- **PUT:**
    - ***'/:subjectid/:sectionnum/:labsectionnum'*** enrolls the student into the section specified by the parameters; 'subjectid', 'sectionnum', and 'labsectionnum'. Returns a status message.
- **DELETE:**
    - ***'/:subjectid/:sectionnum/:labsectionnum':*** withdraws the student from the section specified by the parameters; 'subjectid', 'sectionnum', and 'labsectionnum'. Returns a status message.
    - ***'/subject/:subjectid':*** drops the subject specified by the parameter 'subjectid' for the student. Returns a status message.

## Data structure

These are the structs used for data handling, whether recieving or sending, they match the structure of the JSON data that should be sent to the routes and that will be sent back by the GET requests. Anything with `binding:"required"` must be in the JSON data sent, and anything without it can be discarded when sending the JSON data.

### Student
```GO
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

    type UpdateStudent struct {
	CumGPA       float64 `binding:"required"`
	SemGPA       float64 `binding:"required"`
	Credits      int64   `binding:"required"`
	CoursesTaken []int64 `binding:"required"`
    }

    type User struct {
	StudentID int64  `binding:"required"`
	Password  string `binding:"required"`
    }
```

### Subject

```go
    type Subject struct {
	Id            int64  `binding:"required"`
	Name          string `binding:"required"`
	Acronym       string `binding:"required"`
	Prerequisites []int64
	Credit        int64 `binding:"required"`
    }

    type SubjectIDList struct {
	IDs []int64 `binding:"required"`
    }
```

### Admin

```go
    type Admin struct {
	Id       int64  `binding:"required"`
	Password string `binding:"required"`
    }
```

## Examples

Here are a couple examples of the code behind the routes:

### Adding a subject

#### Request

    POST

#### Route:

    http://localhost:8080/admin/subjects

#### Code

```go
// Retrieving the JSON data sent to the route
    func addSubject(con *gin.Context) {
        var subject models.Subject

	err := con.ShouldBindJSON(&subject)
	if err != nil {
        con.JSON(http.StatusBadRequest, gin.H{"message": "Could not parse data"})
		return
	}

	err = subject.AddSubject()
	if err != nil {
        con.JSON(http.StatusInternalServerError, gin.H{"message": "Could not add subject"})
		return
	}

	con.JSON(http.StatusOK, gin.H{"message": "Subject added", "Subject": subject})
    }

// Adding the subject into the database
    func (s *Subject) AddSubject() error {
	subjectsQuery := `INSERT INTO subjects (id, name,acronym,credit)
	VALUES (?,?,?,?)`
	prereqsQuery := `INSERT INTO prereqs (subjectID,prereqID) VALUES (?,?)`

	if s.Prerequisites != nil {
		for _, id := range s.Prerequisites {
			_, err := GetSubjectByID(id)
			if err != nil {
				return err
			}
		}
	}

	pQuery, err := db.DB.Prepare(prereqsQuery)
	if err != nil {
		return err
	}
	defer pQuery.Close()

	sQuery, err := db.DB.Prepare(subjectsQuery)
	if err != nil {
		return err
	}
	defer sQuery.Close()

	result, err := sQuery.Exec(s.Id, s.Name, s.Acronym, s.Credit)
	if err != nil {
		return err
	}

	if s.Prerequisites != nil {
		for _, id := range s.Prerequisites {
			_, err = pQuery.Exec(s.Id, id)
			if err != nil {
				return err
			}
		}
	}

	_, err = result.LastInsertId()
	return err
    }
```

### Getting the marks of a student

#### Request

    GET

#### Route

    http://localhost:8080/enroll/marks

#### Code

```go
// Handling the data sent by the request and making sure the student exists in the data base.
    func getMarks(con *gin.Context) {
	studentid := con.GetInt64("studentID")
	student, err := models.GetStudentByID(studentid)
	if err != nil {
		con.JSON(http.StatusInternalServerError, gin.H{"message": "Could not find student"})
		return
	}

	marks, err := student.GetAllMarks()
	if err != nil {
		con.JSON(http.StatusInternalServerError, gin.H{"message": "Could not get marjs"})
		return
	}

	con.JSON(http.StatusOK, marks)
    }

// Getting all the marks from the data base.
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
```

## What I learned

This project's structure is very similar to my [previous API project](https://github.com/Omar-Zarraa/Event-Management-Website-REST-API) I did at the end of [Maximilian Schwarzmuller's Go course](https://www.udemy.com/course/go-the-complete-guide) as I used what I learned from that project to build this one, but I also learned more about APIs from this project.

- For certain functionalities I had to use more features of Go and the Gin framework which I had to learn about before using.
- Backend architecture is very important and I must look more into it in the near future.
- A database system does not have to be complicated if the data it is storing and the project it is being used for are not.