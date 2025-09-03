package models

import "github.com/Omar-Zarraa/Uni_enrollment_API/db"

type Subject struct {
	Id           int64  `binding:"required"`
	Name         string `binding:"required"`
	Acronym      string `binding:"required"`
	Prerequisite string
	Credit       int64 `binding:"required"`
}

func GetSubjects() ([]Subject, error) {
	query := "SELECT * FROM Subjects"

	rows, err := db.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subjects = []Subject{}

	for rows.Next() {
		var subject Subject
		err := rows.Scan(&subject.Id, &subject.Name, &subject.Acronym, &subject.Prerequisite, &subject.Credit)
		if err != nil {
			return nil, err
		}
		subjects = append(subjects, subject)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return subjects, nil
}

func (s *Subject) AddSubject() error {
	insertQuery := `INSERT INTO subjects (id, name,acronym,prerequisite,credit)
	VALUES (?,?,?,?,?)`

	pQuery, err := db.DB.Prepare(insertQuery)
	if err != nil {
		return err
	}
	defer pQuery.Close()

	result, err := pQuery.Exec(s.Id, s.Name, s.Acronym, s.Prerequisite, s.Credit)
	if err != nil {
		return err
	}

	_, err = result.LastInsertId()
	return err
}
