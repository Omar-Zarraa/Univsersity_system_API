package routes

import (
	"net/http"
	"strconv"

	"github.com/Omar-Zarraa/University_system_API/models"
	"github.com/gin-gonic/gin"
)

// addSectionForSubject takes the JSON data for the section and calls on the 'AddSectionForSubject'
// to add the section to the data base.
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

// getSectionsForAllSubjects retrieves all the sections in the data base by calling on 'GetSectionsForAllSubjects'
// and sends them as JSON data
func getSectionsForAllSubjects(con *gin.Context) {
	sections, err := models.GetSectionsForAllSubjects()
	if err != nil {
		con.JSON(http.StatusInternalServerError, gin.H{"message": "Could not get sections"})
		return
	}

	con.JSON(http.StatusOK, sections)
}

// getSectionsBySubjectID uses the 'subjectid' parameter in the route to get the sections for that subject
// by calling on 'GetSectionsBySubjectID' and sends them back as JSON data
func getSectionsBySubjectID(con *gin.Context) {
	subjectID, err := strconv.ParseInt(con.Param("subjectid"), 10, 64)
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

// updateSection uses the parameters 'subjectid', 'sectionnum', and 'labsectionnum' to identify the section
// to be updated and updates the data base using the updated information sent to it as JSON data.
func updateSection(con *gin.Context) {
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

	labsectionum, err := strconv.ParseInt(con.Param("labsectionnum"), 10, 64)
	if err != nil {
		con.JSON(http.StatusBadRequest, gin.H{"message": "Invalid num format"})
		return
	}

	_, err = models.GetSection(subjectID, sectionnum, labsectionum)
	if err != nil {
		con.JSON(http.StatusInternalServerError, gin.H{"message": "Could not find section"})
		return
	}

	var updatedInfo models.UpdatedSection

	err = con.ShouldBindJSON(&updatedInfo)
	if err != nil {
		con.JSON(http.StatusBadRequest, gin.H{"message": "Could not parse data"})
		return
	}

	var updatedSection = models.Section{
		SubjectID:     subjectID,
		Classroom:     updatedInfo.Classroom,
		Day:           updatedInfo.Day,
		Period:        updatedInfo.Period,
		Professor:     updatedInfo.Professor,
		NumOfSeats:    updatedInfo.NumOfSeats,
		SectionNum:    sectionnum,
		LabSectionNum: labsectionum,
	}

	err = updatedSection.UpdateSection()
	if err != nil {
		con.JSON(http.StatusInternalServerError, gin.H{"message": "Could not update section"})
		return
	}

	con.JSON(http.StatusOK, gin.H{"message": "section updated", "section": updatedSection})
}

// func updateSectionSeats(con *gin.Context) {
// 	subjectID, err := strconv.ParseInt(con.Param("subjectid"), 10, 64)
// 	if err != nil {
// 		con.JSON(http.StatusBadRequest, gin.H{"message": "Invalid ID format"})
// 		return
// 	}

// 	sectionnum, err := strconv.ParseInt(con.Param("sectionnum"), 10, 64)
// 	if err != nil {
// 		con.JSON(http.StatusBadRequest, gin.H{"message": "Invalid num format"})
// 		return
// 	}

// 	labsectionum, err := strconv.ParseInt(con.Param("labsectionnum"), 10, 64)
// 	if err != nil {
// 		con.JSON(http.StatusBadRequest, gin.H{"message": "Invalid num format"})
// 		return
// 	}

// 	section, err := models.GetSection(subjectID, sectionnum, labsectionum)
// 	if err != nil {
// 		con.JSON(http.StatusInternalServerError, gin.H{"message": "Could not find section"})
// 		return
// 	}

// 	var increment models.Increment
// 	err = con.ShouldBindJSON(&increment)
// 	if err != nil {
// 		con.JSON(http.StatusBadRequest, gin.H{"message": "Could not parse data"})
// 		return
// 	}

// 	err = section.UpdateSectionSeats(increment.Val)
// 	if err != nil {
// 		con.JSON(http.StatusInternalServerError, gin.H{"message": "Could not update section seats"})
// 		return
// 	}

// 	con.JSON(http.StatusOK, gin.H{"message": "section seats updated"})
// }

// getSection uses the parameters 'subjectid', 'sectionnum', and 'labsectionnum' to identify the desired section
// and calls on 'GetSection' to retrieve it and send it back as JSON data.
func getSection(con *gin.Context) {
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

	section, err := models.GetSection(subjectID, sectionnum, labsectionnum)
	if err != nil {
		con.JSON(http.StatusInternalServerError, gin.H{"message": "Could not find section"})
		return
	}

	con.JSON(http.StatusOK, section)
}

// deleteSection uses the parameters 'subjectid', 'sectionnum', and 'labsectionnum' to identify the section
// and deletes it from the database by calling on 'DeleteSection'
func deleteSection(con *gin.Context) {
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

	section, err := models.GetSection(subjectID, sectionnum, labsectionnum)
	if err != nil {
		con.JSON(http.StatusInternalServerError, gin.H{"message": "Could not find section"})
		return
	}

	err = section.DeleteSection()
	if err != nil {
		con.JSON(http.StatusInternalServerError, gin.H{"message": "Could not delete section"})
		return
	}

	con.JSON(http.StatusOK, gin.H{"message": "Section deleted"})
}
