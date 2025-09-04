package utils

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// secretKey is the key used to hash the password.
const secretKey = "whoops"

// GenerateAuthToken takes the studentID as parameters and generates and returns the authentication token, might also return an error.
func GenerateAuthToken(studentID int64) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"studentID":  studentID,
		"exp":    time.Now().Add(time.Hour * 2).Unix(),
	})

	return token.SignedString([]byte(secretKey))
}

// VerifyAuthToken takes the token as a parameter and verifies if its valid or not, returns the userId and possibly an error.
func VerifyAuthToken(token string) (int64, error) {
	parsedToken, err := jwt.Parse(token, func(t *jwt.Token) (any, error) {
		_, ok := t.Method.(*jwt.SigningMethodHMAC)
		if !ok {
			return nil, errors.New("Unexpected signing method")
		}
		return []byte(secretKey), nil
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
	userId := int64(claims["studentID"].(float64))
	return userId, nil
}
