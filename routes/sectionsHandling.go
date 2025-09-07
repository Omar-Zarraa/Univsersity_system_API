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
