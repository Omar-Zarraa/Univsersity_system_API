package main

import (
	"github.com/Omar-Zarraa/University_system_API/db"
	"github.com/Omar-Zarraa/University_system_API/routes"
	"github.com/gin-gonic/gin"
)

// Main package and function used to initialize the data base and run the server
func main() {
	db.InitDB()
	server := gin.Default()

	routes.RegisterRoutes(server)

	server.Run(":8080")
}
