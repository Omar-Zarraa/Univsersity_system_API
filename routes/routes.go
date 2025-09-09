package routes

import (
	"github.com/Omar-Zarraa/Uni_enrollment_API/middlewares"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(server *gin.Engine) {
	admin := server.Group("/admin")
	admin.Use(middlewares.AuthenticateAdmin)
	admin.GET("/subjects", getSubjects)
	admin.POST("/subjects", addSubject)
	admin.GET("/students", getStudnts)
	admin.POST("/students", addStudent)
	admin.GET("/students/:id", getStudentByID)
	admin.PUT("/students/:id", updateStudent)
	admin.POST("/section", addSectionForSubject)
	admin.PUT("/section/:subjectid/:sectionnum/:labsectionnum", updateSection)
	admin.DELETE("/:subjectid/:sectionnum/:labsectionnum", deleteSection)
	admin.PUT("/updatemarks/:studentid/:subjectid", updateMarks)
	admin.DELETE("/subject/:subjectid", deleteSubject)

	server.POST("/students/login", studentLogin)
	server.POST("/admin", addAdmin)
	server.POST("/admin/login", adminLogin)
	server.GET("/sections", getSectionsForAllSubjects)
	server.GET("/sections/:subjectid", getSectionsBySubjectID)
	server.GET("/sections/:subjectid/:sectionnum/:labsectionnum", getSection)

	enroll := server.Group("/enroll")
	enroll.Use(middlewares.AuthenticateStudent)
	enroll.PUT("/:subjectid/:sectionnum/:labsectionnum", enrollStudent)
	enroll.GET("/sections", getEnrolledSections)
	enroll.DELETE("/:subjectid/:sectionnum/:labsectionnum", withdraw)
	enroll.POST("/sections", saveSections)
	enroll.GET("/marks", getMarks)
	enroll.DELETE("/subject/:subjectid", dropSubject)
}
