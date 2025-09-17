package utils

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// secretKey is the key used to hash the password.
const studentKey = "whoops"
const adminKey = "wawaawwawawawawaw"

// GenerateStudentToken takes the studentID as parameters and generates and returns the authentication token, might also return an error.
func GenerateStudentToken(studentID int64) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"studentID": studentID,
		"exp":       time.Now().Add(time.Hour * 2).Unix(),
	})

	return token.SignedString([]byte(studentKey))
}

// GenerateAdminToken takes the adminID as parameters and generates and returns the authentication token, might also return an error.
func GenerateAdminToken(adminID int64) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"adminID": adminID,
		"exp":     time.Now().Add(time.Hour * 2).Unix(),
	})

	return token.SignedString([]byte(adminKey))
}

// VerifyStudentToken takes the token as a parameter and verifies if its valid or not, returns the studentID and possibly an error.
func VerifyStudentToken(token string) (int64, error) {
	parsedToken, err := jwt.Parse(token, func(t *jwt.Token) (any, error) {
		_, ok := t.Method.(*jwt.SigningMethodHMAC)
		if !ok {
			return nil, errors.New("Unexpected signing method")
		}
		return []byte(studentKey), nil
	})

	if err != nil {
		return 0, errors.New("Could not parse token")
	}

	if !parsedToken.Valid {
		return 0, errors.New("Invalid token")
	}

	claims, ok := parsedToken.Claims.(jwt.MapClaims)
	if !ok {
		return 0, errors.New("Invalid token claims")
	}

	// studentID := claims["studentID"].(string)
	studentID := int64(claims["studentID"].(float64))
	return studentID, nil
}

// VerifyAdminToken takes the token as a parameter and verifies if its valid or not, returns the adminID and possibly an error.
func VerifyAdminToken(token string) (int64, error) {
	parsedToken, err := jwt.Parse(token, func(t *jwt.Token) (any, error) {
		_, ok := t.Method.(*jwt.SigningMethodHMAC)
		if !ok {
			return nil, errors.New("Unexpected signing method")
		}
		return []byte(adminKey), nil
	})

	if err != nil {
		return 0, errors.New("Could not parse token")
	}

	if !parsedToken.Valid {
		return 0, errors.New("Invalid token")
	}

	claims, ok := parsedToken.Claims.(jwt.MapClaims)
	if !ok {
		return 0, errors.New("Invalid token claims")
	}

	// studentID := claims["studentID"].(string)
	adminID := int64(claims["adminID"].(float64))
	return adminID, nil
}
