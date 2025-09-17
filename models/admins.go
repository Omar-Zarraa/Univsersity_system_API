// The models package is used to specify the structure of the data used in the API and direct handling of the data base.
package models

import (
	"errors"

	"github.com/Omar-Zarraa/University_system_API/db"
	"github.com/Omar-Zarraa/University_system_API/utils"
)

// Admin is the main structure for the admin information
type Admin struct {
	Id       int64  `binding:"required"`
	Password string `binding:"required"`
}

// AddAdmin uses and INSERT query to insert the Admin information sent to it.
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

// ValidateAdmin uses a SELECT query and the Admin information sent to it to verify the existence and password
// of said admin.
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
