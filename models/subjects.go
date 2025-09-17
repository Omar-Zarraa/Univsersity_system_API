package models

import "github.com/Omar-Zarraa/University_system_API/db"

// Subject is the main struct used to define the structure of the subject data.
type Subject struct {
	Id            int64  `binding:"required"`
	Name          string `binding:"required"`
	Acronym       string `binding:"required"`
	Prerequisites []int64
	Credit        int64 `binding:"required"`
}

// Prereq is used to link a subject with its prerequisites.
type Prereq struct {
	SubjectID int64 `binding:"required"`
	PrereqID  int64 `binding:"required"`
}

// SubjectIDList is used in the 'updatePrereqs' method.
type SubjectIDList struct {
	IDs []int64 `binding:"required"`
}

// GetSubjects uses two SELECT queries to fetch all the subject information in the data base and return it as a list.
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

// AddSubject uses two INSERT queries to insert the information of the Subject that called it into the data base.
func (s *Subject) AddSubject() error {
	subjectsQuery := `INSERT INTO subjects (id, name,acronym,credit)
	VALUES (?,?,?,?)`
	prereqsQuery := `INSERT INTO prereqs (subjectID,prereqID) VALUES (?,?)`

	if s.Prerequisites != nil {
		for _, id := range s.Prerequisites {
			_, err := GetSubjectByID(id)
			if err != nil {
				return err
			}
		}
	}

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

// GetSubjectByID uses two SELECT queries to fetch the subject specified by the 'id' parameter.
func GetSubjectByID(id int64) (*Subject, error) {
	subjectQuery := "SELECT * FROM subjects WHERE id = ?"
	prereqsQuery := "SELECT prereqID FROM prereqs WHERE subjectID = ?"

	pQuery, err := db.DB.Prepare(prereqsQuery)
	if err != nil {

		return nil, err
	}

	row := db.DB.QueryRow(subjectQuery, id)
	var subject Subject
	err = row.Scan(&subject.Id, &subject.Name, &subject.Acronym, &subject.Credit)
	if err != nil {
		return nil, err
	}

	rows, err := pQuery.Query(subject.Id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	if rows != nil {
		for rows.Next() {
			var prereq Prereq
			err = rows.Scan(&prereq.PrereqID)
			if err != nil {
				return nil, err
			}
			subject.Prerequisites = append(subject.Prerequisites, prereq.PrereqID)
		}
	}

	return &subject, nil
}

// DeleteSubject uses two DELETE queries to delete the information of the Subject that called from the data base.
func (su *Subject) DeleteSubject() error {
	query := "DELETE FROM subjects WHERE id = ?"
	prereqQuery := "DELETE FROM prereqs WHERE subjectID = ? OR prereqID = ?"

	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	prereqStmt, err := db.DB.Prepare(prereqQuery)
	if err != nil {
		return err
	}
	defer prereqStmt.Close()

	_, err = prereqStmt.Exec(su.Id, su.Id)
	if err != nil {
		return err
	}

	_, err = stmt.Exec(su.Id)

	return err
}

// UpdatePrereqs uses an INSERT query to add more prereqs, given by the 'prereqs' parameter, for the Subject that called it.
func (su *Subject) UpdatePrereqs(prereqs []Subject) error {
	query := "INSERT INTO prereqs (subjectID, prereqID) VALUES (?,?)"

	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, prereq := range prereqs {
		_, err = stmt.Exec(su.Id, prereq.Id)
		if err != nil {
			return err
		}
	}

	return nil
}
