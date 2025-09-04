package models

import (
	"github.com/Omar-Zarraa/Uni_enrollment_API/db"
)

type Subject struct {
	Id            int64  `binding:"required"`
	Name          string `binding:"required"`
	Acronym       string `binding:"required"`
	Prerequisites []int64
	Credit        int64 `binding:"required"`
}

type Prereq struct {
	SubjectID int64 `binding:"required"`
	PrereqID  int64 `binding:"required"`
}

func GetSubjects() ([]Subject, error) {
	subjectsQuery := "SELECT * FROM Subjects"
	prereqsQuery := "SELECT * FROM prereqs WHERE subjectID = ?"

	pQuery, err := db.DB.Prepare(prereqsQuery)
	if err != nil {
		return nil, err
	}

	rowsS, err := db.DB.Query(subjectsQuery)
	if err != nil {
		return nil, err
	}
	defer rowsS.Close()

	var subjects = []Subject{}

	for rowsS.Next() {
		var subject Subject
		err := rowsS.Scan(&subject.Id, &subject.Name, &subject.Acronym, &subject.Credit)
		if err != nil {
			return nil, err
		}
		rowsP, err := pQuery.Query(subject.Id)
		if err != nil {
			return nil, err
		}
		defer rowsP.Close()

		for rowsP.Next() {
			var prereq Prereq
			err = rowsP.Scan(&prereq.SubjectID, &prereq.PrereqID)
			if err != nil {
				return nil, err
			}

			subject.Prerequisites = append(subject.Prerequisites, prereq.PrereqID)
		}
		subjects = append(subjects, subject)
	}

	if err = rowsS.Err(); err != nil {
		return nil, err
	}

	return subjects, nil
}

func (s *Subject) AddSubject() error {
	subjectsQuery := `INSERT INTO subjects (id, name,acronym,credit)
	VALUES (?,?,?,?)`
	prereqsQuery := `INSERT INTO prereqs (subjectID,prereqID) VALUES (?,?)`

	pQuery, err := db.DB.Prepare(prereqsQuery)
	if err != nil {
		return err
	}
	defer pQuery.Close()

	sQuery, err := db.DB.Prepare(subjectsQuery)
	if err != nil {
		return err
	}
	defer sQuery.Close()

	result, err := sQuery.Exec(s.Id, s.Name, s.Acronym, s.Credit)
	if err != nil {
		return err
	}

	if s.Prerequisites != nil {
		for _, id := range s.Prerequisites {
			_, err = pQuery.Exec(s.Id, id)
			if err != nil {
				return err
			}
		}
	}

	_, err = result.LastInsertId()
	return err
}
