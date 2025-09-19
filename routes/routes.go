// The routes package handles everything related to the server directly such as fetching and sending data
package routes

import (
	"github.com/Omar-Zarraa/University_system_API/middlewares"
	"github.com/gin-gonic/gin"
)

// RegisterRoutes is used to set the routes and request types for each command
func RegisterRoutes(server *gin.Engine) {
	admin := server.Group("/admin")
	admin.Use(middlewares.AuthenticateAdmin)
	admin.POST("/subjects", addSubject)
	admin.POST("/students", addStudent)
	admin.POST("/section", addSectionForSubject)
	admin.GET("/subjects", getSubjects)
	admin.GET("/students", getStudents)
	admin.GET("/students/:id", getStudentByID)
	admin.PUT("/students/:id", updateStudent)
	admin.PUT("/section/:subjectid/:sectionnum/:labsectionnum", updateSection)
	admin.PUT("/marks/:studentid/:subjectid", updateMarks)
	admin.PUT("/prereqs/:subjectid", updatePrereqs)
	admin.DELETE("/subject/:subjectid", deleteSubject)
	admin.DELETE("/section/:subjectid/:sectionnum/:labsectionnum", deleteSection)

	server.POST("/students/login", studentLogin)
	server.POST("/admin", addAdmin)
	server.POST("/admin/login", adminLogin)
	server.GET("/sections", getSectionsForAllSubjects)
	server.GET("/sections/:subjectid", getSectionsBySubjectID)
	server.GET("/sections/:subjectid/:sectionnum/:labsectionnum", getSection)

	enroll := server.Group("/enroll")
	enroll.Use(middlewares.AuthenticateStudent)
	enroll.POST("/sections", saveSections)
	enroll.GET("/marks", getMarks)
	enroll.GET("/sections", getEnrolledSections)
	enroll.PUT("/:subjectid/:sectionnum/:labsectionnum", enrollStudent)
	enroll.DELETE("/:subjectid/:sectionnum/:labsectionnum", withdraw)
	enroll.DELETE("/subject/:subjectid", dropSubject)
}
