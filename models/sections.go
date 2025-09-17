package models

import "github.com/Omar-Zarraa/University_system_API/db"

// Section is the main struct that specifies the structure of Section information.
type Section struct {
	SubjectID     int64 `binding:"required"`
	Classroom     string
	Day           int64
	Period        int64
	Professor     string
	NumOfSeats    int64
	SectionNum    int64 `binding:"required"`
	LabSectionNum int64 `binding:"required"`
}

// UpdatedSection is used to handle the data sent to update a section, mainly so that the front end doesn't need
// to send too much useles information.
type UpdatedSection struct {
	Classroom  string
	Day        int64
	Period     int64
	Professor  string
	NumOfSeats int64
}

// Increment is used to tell whether to increase or decrease the number of seats in a section in
// 'UpdateSectionSeats' method.
type Increment struct {
	Val bool
}

// AddSectionForSubject uses an INSERT query and the Section information sent to it to insert it into the data base.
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

// GetSectionsForAllSubjects uses a SELECT query to retrieve all the sections in the data base and return them as a list.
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

// GetSectionsBySubjectID uses the 'subjectID' parameter and a SELECT query to find all the sections belonging to that
// subject and returns them as an array.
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

// GetSection uses the parameter 'subjectID', 'sectionNum', and 'labsectionnum' and a SELECT query to find
// the specified section and returns it.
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

// UpdateSectionSeats uses the parameter 'increment' and an UPDATE query to update the seats of the section that\
// called it.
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

// DeleteSection uses a DELETE query to delete the section information of the section that called it from the data base.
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
