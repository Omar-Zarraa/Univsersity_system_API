package routes

import (
	"net/http"

	"github.com/Omar-Zarraa/Uni_enrollment_API/models"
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
