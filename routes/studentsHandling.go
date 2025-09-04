package routes

import (
	"net/http"
	"strconv"

	"github.com/Omar-Zarraa/Uni_enrollment_API/models"
	"github.com/Omar-Zarraa/Uni_enrollment_API/utils"
	"github.com/gin-gonic/gin"
)

func getStudnts(con *gin.Context) {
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
		CumGPA:       updatedInfo.CumGPA,
		SemGPA:       updatedInfo.SemGPA,
		Credits:      updatedInfo.Credits,
		CoursesTaken: updatedInfo.CoursesTaken,
	}

	updatedStudent.Id = studentID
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
