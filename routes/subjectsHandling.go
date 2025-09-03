package routes

import (
	"net/http"

	"github.com/Omar-Zarraa/Uni_enrollment_API/models"
	"github.com/gin-gonic/gin"
)

func getSubjects(con *gin.Context) {
	subjects, err := models.GetSubjects()
	if err != nil {
		con.JSON(http.StatusInternalServerError, gin.H{"message": "Could not fetch subjects"})
		return
	}

	con.JSON(http.StatusOK, subjects)
}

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
