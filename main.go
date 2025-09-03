package main

import (
	"github.com/Omar-Zarraa/Uni_enrollment_API/db"
	"github.com/Omar-Zarraa/Uni_enrollment_API/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	db.InitDB()
	server := gin.Default()

	routes.RegisterRoutes(server)

	server.Run(":8080")
}
