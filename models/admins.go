package models

import (
	"errors"

	"github.com/Omar-Zarraa/Uni_enrollment_API/db"
	"github.com/Omar-Zarraa/Uni_enrollment_API/utils"
)

type Admin struct {
	Id       int64  `binding:"required"`
	Password string `binding:"required"`
}

func (a *Admin) AddAdmin() error {
	query := "INSERT INTO admins (id,password) VALUES (?,?)"

	pQuery, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer pQuery.Close()

	hashedPass, err := utils.HashPassword(a.Password)
	if err != nil {
		return err
	}

	result, err := pQuery.Exec(a.Id, hashedPass)
	if err != nil {
		return err
	}

	_, err = result.LastInsertId()
	return err
}

func (a *Admin) ValidateAdmin() error {
	query := "SELECT password FROM admins WHERE id = ?"
	row := db.DB.QueryRow(query, a.Id)

	var retrievedPass string
	err := row.Scan(&retrievedPass)
	if err != nil {
		return errors.New("Inavlid credentials")
	}

	if !utils.CheckPasswordHash(a.Password, retrievedPass) {
		return errors.New("Invalid credentials")
	}

	return nil
}
