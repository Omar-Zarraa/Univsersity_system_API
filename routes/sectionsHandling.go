package routes

import (
	"net/http"
	"strconv"

	"github.com/Omar-Zarraa/Uni_enrollment_API/models"
	"github.com/gin-gonic/gin"
)

func addSectionForSubject(con *gin.Context) {
	var section models.Section

	err := con.ShouldBindJSON(&section)
	if err != nil {
		con.JSON(http.StatusBadRequest, gin.H{"message": "Could not parse data"})
		return
	}

	err = section.AddSectionForSubject()
	if err != nil {
		con.JSON(http.StatusInternalServerError, gin.H{"message": "Could not add section"})
		return
	}

	con.JSON(http.StatusOK, gin.H{"message": "section added", "section": section})
}

func getSectionsForAllSubjects(con *gin.Context) {
	sections, err := models.GetSectionsForAllSubjects()
	if err != nil {
		con.JSON(http.StatusInternalServerError, gin.H{"message": "Could not get sections"})
		return
	}

	con.JSON(http.StatusOK, sections)
}

func getSectionsBySubjectID(con *gin.Context) {
	subjectID, err := strconv.ParseInt(con.Param("id"), 10, 64)
	if err != nil {
		con.JSON(http.StatusBadRequest, gin.H{"message": "Invalid ID format"})
		return
	}

	sections, err := models.GetSectionsBySubjectID(subjectID)
	if err != nil {
		con.JSON(http.StatusInternalServerError, gin.H{"message": "Could not get sections"})
		return
	}

	con.JSON(http.StatusOK, sections)
}
