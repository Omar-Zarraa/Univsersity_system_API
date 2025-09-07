package models

import (
	"github.com/Omar-Zarraa/Uni_enrollment_API/db"
)

type Section struct {
	SubjectID     int64 `binding:"required"`
	Classroom     string
	Day           int64  `binding:"required"`
	Period        int64  `binding:"required"`
	Professor     string `binding:"required"`
	NumOfSeats    int64
	SectionNum    int64 `binding:"required"`
	LabSectionNum int64
}

type UpdatedSection struct {
	Classroom  string
	Day        int64  `binding:"required"`
	Period     int64  `binding:"required"`
	Professor  string `binding:"required"`
	NumOfSeats int64
}

type Increment struct {
	Val bool
}

func (se *Section) AddSectionForSubject() error {
	query := "INSERT INTO sections (subjectid,classroom,day,period,professor,numofseats,sectionnum,labsectionnum) VALUES (?,?,?,?,?,?,?,?)"
	pQuery, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer pQuery.Close()

	result, err := pQuery.Exec(se.SubjectID, se.Classroom, se.Day, se.Period, se.Professor, se.NumOfSeats, se.SectionNum, se.LabSectionNum)
	if err != nil {
		return err
	}

	_, err = result.LastInsertId()
	return err
}

func GetSectionsForAllSubjects() ([]Section, error) {
	query := "SELECT * FROM sections"

	rows, err := db.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sectionList = []Section{}

	for rows.Next() {
		var section Section
		err = rows.Scan(
			&section.SubjectID,
			&section.Classroom,
			&section.Day,
			&section.Period,
			&section.Professor,
			&section.NumOfSeats,
			&section.SectionNum,
			&section.LabSectionNum)
		if err != nil {
			return nil, err
		}

		sectionList = append(sectionList, section)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return sectionList, nil
}

func GetSectionsBySubjectID(subjectID int64) ([]Section, error) {
	query := "SELECT * FROM sections WHERE subjectid = ?"
	pQuery, err := db.DB.Prepare(query)
	if err != nil {
		return nil, err
	}
	defer pQuery.Close()

	rows, err := pQuery.Query(subjectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sectionList = []Section{}

	for rows.Next() {
		var section Section
		err = rows.Scan(
			&section.SubjectID,
			&section.Classroom,
			&section.Day,
			&section.Period,
			&section.Professor,
			&section.NumOfSeats,
			&section.SectionNum,
			&section.LabSectionNum)
		if err != nil {
			return nil, err
		}
		sectionList = append(sectionList, section)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return sectionList, nil
}

func GetSection(subjectID, sectionNum, labsectionnum int64) (*Section, error) {
	query := "SELECT * FROM sections WHERE subjectid = ? AND sectionnum = ? AND labsectionnum = ?"
	pQuery, err := db.DB.Prepare(query)
	if err != nil {
		return nil, err
	}
	defer pQuery.Close()

	row := pQuery.QueryRow(subjectID, sectionNum, labsectionnum)

	var section Section
	err = row.Scan(
		&section.SubjectID,
		&section.Classroom,
		&section.Day,
		&section.Period,
		&section.Professor,
		&section.NumOfSeats,
		&section.SectionNum,
		&section.LabSectionNum)
	if err != nil {
		return nil, err
	}

	return &section, nil
}

func (se Section) UpdateSection() error {
	query := `
	UPDATE sections
	SET classroom = ?, day = ?, period = ?, professor = ?, numofseats = ?
	WHERE subjectid = ? AND sectionnum = ? AND labsectionnum = ?
	`

	pQuery, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}

	_, err = pQuery.Exec(
		se.Classroom,
		se.Day,
		se.Period,
		se.Professor,
		se.NumOfSeats,
		se.SubjectID,
		se.SectionNum,
		se.LabSectionNum)
	if err != nil {

		return err
	}

	return nil
}

func (se Section) UpdateSectionSeats(increment bool) error {
	query := `
	UPDATE sections
	SET numofseats = numofseats + ?
	WHERE subjectid = ? AND sectionnum = ? AND labsectionnum = ?
	`

	var change int64 = -1
	if increment {
		change = 1
	}

	pQuery, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}

	_, err = pQuery.Exec(change, se.SubjectID, se.SectionNum, se.LabSectionNum)
	return err
}

func (se Section) DeleteSection() error {
	query := "DELETE FROM sections WHERE subjectid = ? AND sectionnum = ? AND labsectionnum = ?"
	pQuery, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer pQuery.Close()

	_, err = pQuery.Exec(se.SubjectID, se.SectionNum, se.LabSectionNum)

	return err

}
