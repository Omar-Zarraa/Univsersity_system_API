package routes

import (
	"net/http"
	"strconv"

	"github.com/Omar-Zarraa/Uni_enrollment_API/models"
	"github.com/Omar-Zarraa/Uni_enrollment_API/utils"
	"github.com/gin-gonic/gin"
)

func getStudents(con *gin.Context) {
	students, err := models.GetStudents()
	if err != nil {
		con.JSON(http.StatusInternalServerError, gin.H{"message": "Could not fetch students"})
		return
	}

	con.JSON(http.StatusOK, students)
}

func addStudent(con *gin.Context) {
	var student models.Student

	err := con.ShouldBindJSON(&student)
	if err != nil {
		con.JSON(http.StatusBadRequest, gin.H{"message": "Could not parse data"})
		return
	}

	err = student.AddStudent()
	if err != nil {
		con.JSON(http.StatusInternalServerError, gin.H{"message": "Could not add student"})
		return
	}

	con.JSON(http.StatusOK, gin.H{"message": "Student added", "student": student})
}

func getStudentByID(con *gin.Context) {
	studentID, err := strconv.ParseInt(con.Param("id"), 10, 64)
	if err != nil {
		con.JSON(http.StatusBadRequest, gin.H{"message": "Invalid ID format"})
		return
	}

	student, err := models.GetStudentByID(studentID)
	if err != nil {
		con.JSON(http.StatusInternalServerError, gin.H{"message": "Could not find student"})
		return
	}

	con.JSON(http.StatusOK, student)
}

func updateStudent(con *gin.Context) {
	studentID, err := strconv.ParseInt(con.Param("id"), 10, 64)
	if err != nil {
		con.JSON(http.StatusBadRequest, gin.H{"message": "Invalid ID format"})
		return
	}

	_, err = models.GetStudentByID(studentID)
	if err != nil {
		con.JSON(http.StatusInternalServerError, gin.H{"message": "Could not find student"})
		return
	}

	var updatedInfo models.UpdateStudent

	err = con.ShouldBindJSON(&updatedInfo)
	if err != nil {
		con.JSON(http.StatusBadRequest, gin.H{"message": "Could not parse data"})
		return
	}

	var updatedStudent = models.Student{
		Id:           studentID,
		CumGPA:       updatedInfo.CumGPA,
		SemGPA:       updatedInfo.SemGPA,
		Credits:      updatedInfo.Credits,
		CoursesTaken: updatedInfo.CoursesTaken,
	}

	err = updatedStudent.UpdateStudent()
	if err != nil {
		con.JSON(http.StatusInternalServerError, gin.H{"message": "Could not update student"})
		return
	}

	con.JSON(http.StatusOK, gin.H{"messgae": "Student updated", "Student": updatedStudent})
}

func studentLogin(con *gin.Context) {
	var student models.User

	err := con.ShouldBindJSON(&student)
	if err != nil {
		con.JSON(http.StatusBadRequest, gin.H{"message": "Could not parse data"})
		return
	}

	err = student.ValidateStudent()
	if err != nil {
		con.JSON(http.StatusUnauthorized, gin.H{"message": err.Error()})
		return
	}

	token, err := utils.GenerateStudentToken(student.StudentID)
	if err != nil {
		con.JSON(http.StatusInternalServerError, gin.H{"message": "Could not authenticate student"})
		return
	}

	con.JSON(http.StatusOK, gin.H{"message": "Login successful", "token": token})
}

func enrollStudent(con *gin.Context) {
	subjectID, err := strconv.ParseInt(con.Param("subjectid"), 10, 64)
	if err != nil {
		con.JSON(http.StatusBadRequest, gin.H{"message": "Invalid ID format"})
		return
	}

	sectionnum, err := strconv.ParseInt(con.Param("sectionnum"), 10, 64)
	if err != nil {
		con.JSON(http.StatusBadRequest, gin.H{"message": "Invalid num format"})
		return
	}

	labsectionnum, err := strconv.ParseInt(con.Param("labsectionnum"), 10, 64)
	if err != nil {
		con.JSON(http.StatusBadRequest, gin.H{"message": "Invalid num format"})
		return
	}

	studentid := con.GetInt64("studentID")

	section, err := models.GetSection(subjectID, sectionnum, labsectionnum)
	if err != nil {
		con.JSON(http.StatusInternalServerError, gin.H{"message": "Could not find section"})
		return
	}

	student, err := models.GetStudentByID(studentid)
	if err != nil {
		con.JSON(http.StatusInternalServerError, gin.H{"message": "Could not find student"})
		return
	}

	err = student.Enroll(*section)
	if err != nil {
		con.JSON(http.StatusInternalServerError, gin.H{"message": "Could not enroll student in section"})
		return
	}

	con.JSON(http.StatusOK, gin.H{"message": "Enrolled"})
}

func getEnrolledSections(con *gin.Context) {
	studentid := con.GetInt64("studentID")
	student, err := models.GetStudentByID(studentid)
	if err != nil {
		con.JSON(http.StatusInternalServerError, gin.H{"message": "Could not find student"})
		return
	}

	sections, err := student.GetEnrolledSections()
	if err != nil {
		con.JSON(http.StatusInternalServerError, gin.H{"message": "Could not get sections"})
		return
	}

	con.JSON(http.StatusOK, sections)
}

func withdraw(con *gin.Context) {
	subjectID, err := strconv.ParseInt(con.Param("subjectid"), 10, 64)
	if err != nil {
		con.JSON(http.StatusBadRequest, gin.H{"message": "Invalid ID format"})
		return
	}

	sectionnum, err := strconv.ParseInt(con.Param("sectionnum"), 10, 64)
	if err != nil {
		con.JSON(http.StatusBadRequest, gin.H{"message": "Invalid num format"})
		return
	}

	labsectionnum, err := strconv.ParseInt(con.Param("labsectionnum"), 10, 64)
	if err != nil {
		con.JSON(http.StatusBadRequest, gin.H{"message": "Invalid num format"})
		return
	}

	studentid := con.GetInt64("studentID")

	section, err := models.GetSection(subjectID, sectionnum, labsectionnum)
	if err != nil {
		con.JSON(http.StatusInternalServerError, gin.H{"message": "Could not find section"})
		return
	}

	student, err := models.GetStudentByID(studentid)
	if err != nil {
		con.JSON(http.StatusInternalServerError, gin.H{"message": "Could not find student"})
		return
	}

	err = student.Withdraw(*section)
	if err != nil {
		con.JSON(http.StatusInternalServerError, gin.H{"message": "Could not withdraw student from section"})
		return
	}

	con.JSON(http.StatusOK, gin.H{"message": "Withrdrew"})
}

func saveSections(con *gin.Context) {
	studentid := con.GetInt64("studentID")
	student, err := models.GetStudentByID(studentid)
	if err != nil {
		con.JSON(http.StatusInternalServerError, gin.H{"message": "Could not find student"})
		return
	}

	sections, err := student.GetEnrolledSections()
	if err != nil {
		con.JSON(http.StatusInternalServerError, gin.H{"message": "Could not get enrolled sections"})
		return
	}

	var subjects = make(map[*models.Subject]bool)

	for _, section := range sections {
		subject, err := models.GetSubjectByID(section.SubjectID)
		if err != nil {
			con.JSON(http.StatusInternalServerError, gin.H{"message": "Could not find subject"})
			return
		}
		subjects[subject] = true
	}

	err = student.SaveSections(subjects)
	if err != nil {
		con.JSON(http.StatusInternalServerError, gin.H{"message": "Could not save sections"})
		return
	}

	con.JSON(http.StatusOK, gin.H{"message": "Sections saved"})
}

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

func updateMarks(con *gin.Context) {
	subjectID, err := strconv.ParseInt(con.Param("subjectid"), 10, 64)
	if err != nil {
		con.JSON(http.StatusBadRequest, gin.H{"message": "Invalid ID format"})
		return
	}

	studentID, err := strconv.ParseInt(con.Param("studentid"), 10, 64)
	if err != nil {
		con.JSON(http.StatusBadRequest, gin.H{"message": "Invalid ID format"})
		return
	}

	subject, err := models.GetSubjectByID(subjectID)
	if err != nil {
		con.JSON(http.StatusInternalServerError, gin.H{"message": "Could not find subject"})
		return
	}

	student, err := models.GetStudentByID(studentID)
	if err != nil {
		con.JSON(http.StatusInternalServerError, gin.H{"mesage": "Could not find student"})
		return
	}

	var bindMarks models.BindMarks
	err = con.ShouldBindJSON(&bindMarks)
	if err != nil {
		con.JSON(http.StatusBadRequest, gin.H{"message": "Could not parse data"})
		return
	}

	var newMarks = models.Marks{
		StudentID:  studentID,
		SubjectID:  subjectID,
		Activities: bindMarks.Activities,
		FirstQuiz:  bindMarks.FirstQuiz,
		Mid:        bindMarks.Mid,
		SecondQuiz: bindMarks.SecondQuiz,
		Final:      bindMarks.Final,
	}

	err = student.UpdateSubjectMarks(*subject, newMarks)
	if err != nil {
		con.JSON(http.StatusInternalServerError, gin.H{"message": "Could not update marks"})
		return
	}

	con.JSON(http.StatusOK, gin.H{"message": "Marks updated"})
}

func dropSubject(con *gin.Context) {
	studentid := con.GetInt64("studentID")
	student, err := models.GetStudentByID(studentid)
	if err != nil {
		con.JSON(http.StatusInternalServerError, gin.H{"message": "Could not find student"})
		return
	}

	subjectID, err := strconv.ParseInt(con.Param("subjectid"), 10, 64)
	if err != nil {
		con.JSON(http.StatusBadRequest, gin.H{"message": "Invalid ID format"})
		return
	}

	subject, err := models.GetSubjectByID(subjectID)
	if err != nil {
		con.JSON(http.StatusInternalServerError, gin.H{"message": "Could not find subject"})
		return
	}

	err = student.Drop(*subject)
	if err != nil {
		con.JSON(http.StatusInternalServerError, gin.H{"message": "Could not drop subject"})
		return
	}

	con.JSON(http.StatusOK, gin.H{"message": "Subject dropped"})
}
