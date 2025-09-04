package routes

import "github.com/gin-gonic/gin"

func RegisterRoutes(server *gin.Engine) {
	server.GET("/subjects", getSubjects)
	server.POST("/subjects", addSubject)
	server.GET("/students", getStudnts)
	server.POST("/students", addStudent)
	server.GET("/students/:id", getStudentByID)
	server.PUT("/students/:id", updateStudent)

	server.POST("/students/login", login)
}
