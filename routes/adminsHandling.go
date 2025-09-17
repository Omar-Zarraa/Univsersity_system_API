package routes

import (
	"net/http"

	"github.com/Omar-Zarraa/University_system_API/models"
	"github.com/Omar-Zarraa/University_system_API/utils"
	"github.com/gin-gonic/gin"
)

// addAdmin recieves the JSON data for the admin struct and calls on the 'AddAdmin'
// function to insert the data into the database.
func addAdmin(con *gin.Context) {
	var admin models.Admin

	err := con.ShouldBindJSON(&admin)
	if err != nil {
		con.JSON(http.StatusBadRequest, gin.H{"message": "Could not parse data"})
		return
	}

	err = admin.AddAdmin()
	if err != nil {
		con.JSON(http.StatusInternalServerError, gin.H{"message": "Could not add admin"})
		return
	}

	con.JSON(http.StatusOK, gin.H{"message": "Admin added", "admin": admin})
}

// adminLogin verifies the admin login information and generates an authentication token which it sends back.
func adminLogin(con *gin.Context) {
	var admin models.Admin
	err := con.ShouldBindJSON(&admin)
	if err != nil {
		con.JSON(http.StatusBadRequest, gin.H{"message": "Could not parse data"})
		return
	}

	err = admin.ValidateAdmin()
	if err != nil {
		con.JSON(http.StatusUnauthorized, gin.H{"message": err.Error()})
		return
	}

	token, err := utils.GenerateAdminToken(admin.Id)
	if err != nil {
		con.JSON(http.StatusInternalServerError, gin.H{"message": "Could not authenticate admin"})
		return
	}

	con.JSON(http.StatusOK, gin.H{"message": "Login successful", "token": token})
}
