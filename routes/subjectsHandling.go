package routes

import (
	"net/http"
	"strconv"

	"github.com/Omar-Zarraa/University_system_API/models"
	"github.com/gin-gonic/gin"
)

// getSubjects uses 'GetSubjects' to retrieve all the subjects information in the data base and sends it as JSON data.
func getSubjects(con *gin.Context) {
	subjects, err := models.GetSubjects()
	if err != nil {
		con.JSON(http.StatusInternalServerError, gin.H{"message": "Could not fetch subjects"})
		return
	}

	con.JSON(http.StatusOK, subjects)
}

// addSubject uses the subject data sent to it as JSON data and calls on 'AddSubject' to add it to the data base.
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

// deleteSubject uses the 'subjectid' parameter to fetch the subject and delete it from the data base.
func deleteSubject(con *gin.Context) {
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

	err = subject.DeleteSubject()
	if err != nil {
		con.JSON(http.StatusInternalServerError, gin.H{"message": "Could not delete subject"})
		return
	}

	con.JSON(http.StatusOK, gin.H{"message": "Subject deleted"})
}

// updatePrereqs uses the 'subjectid' parameter to to fetch the subject and uses the JSON data sent to it
// to update its parameters
func updatePrereqs(con *gin.Context) {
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

	var prereqs models.SubjectIDList

	err = con.ShouldBindJSON(&prereqs)
	if err != nil {
		con.JSON(http.StatusBadRequest, gin.H{"message": "Could not parse data"})
		return
	}

	var subjects = []models.Subject{}

	for _, id := range prereqs.IDs {
		subject, err := models.GetSubjectByID(id)
		if err != nil {
			con.JSON(http.StatusInternalServerError, gin.H{"message": "Could not find prereq", "id": id})
			return
		}
		subjects = append(subjects, *subject)
	}

	err = subject.UpdatePrereqs(subjects)
	if err != nil {
		con.JSON(http.StatusInternalServerError, gin.H{"message": "Could not update prerequisites"})
		return
	}

	con.JSON(http.StatusOK, gin.H{"message": "Prerequisites updated"})
}
