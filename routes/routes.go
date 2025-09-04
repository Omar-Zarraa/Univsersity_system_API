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

	server.POST("/students/login", studentLogin)
	server.POST("/admin", addAdmin)
	server.POST("/admin/login", adminLogin)
}
