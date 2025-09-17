// Package middlewares contains the middleware used for password authentication.
package middlewares

import (
	"net/http"

	"github.com/Omar-Zarraa/University_system_API/utils"
	"github.com/gin-gonic/gin"
)

// AuthenticateStudent gets the authentication token sent with the user and sends it to the 'VerifyStudentToken' function.
func AuthenticateStudent(con *gin.Context) {
	token := con.Request.Header.Get("Authorization")

	if token == "" {
		con.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "Not authorized"})
		return
	}

	studentID, err := utils.VerifyStudentToken(token)
	if err != nil {
		con.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "Not authorized"})
		return
	}

	con.Set("studentID", studentID)
	con.Next()
}

// AuthenticateStudent gets the authentication token sent with the user and sends it to the 'VerifyAdminToken' function.
func AuthenticateAdmin(con *gin.Context) {
	token := con.Request.Header.Get("Authorization")

	if token == "" {
		con.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "Not authorized"})
		return
	}

	adminID, err := utils.VerifyAdminToken(token)
	if err != nil {
		con.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "Not authorized"})
		return
	}

	con.Set("adminID", adminID)
	con.Next()
}
