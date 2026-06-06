package services

import (
	"research-project/src/config"
	"research-project/src/models"
)

func ListCooperations() ([]models.Cooperation, error) {
	rows, err := config.DB.Query(
		"SELECT c.id, c.project_id, c.enterprise_name, c.contact_person, c.contact_phone, c.cooperation_type, c.start_date, c.end_date, c.description, c.status, c.created_at, p.name FROM cooperations c LEFT JOIN projects p ON c.project_id = p.id ORDER BY c.created_at DESC",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []models.Cooperation
	for rows.Next() {
		var c models.Cooperation
		rows.Scan(&c.ID, &c.ProjectID, &c.EnterpriseName, &c.ContactPerson, &c.ContactPhone, &c.CooperationType, &c.StartDate, &c.EndDate, &c.Description, &c.Status, &c.CreatedAt, &c.ProjectName)
		list = append(list, c)
	}
	return list, nil
}

func ListCooperationsByProject(projectID int64) ([]models.Cooperation, error) {
	rows, err := config.DB.Query(
		"SELECT c.id, c.project_id, c.enterprise_name, c.contact_person, c.contact_phone, c.cooperation_type, c.start_date, c.end_date, c.description, c.status, c.created_at, p.name FROM cooperations c LEFT JOIN projects p ON c.project_id = p.id WHERE c.project_id = ? ORDER BY c.created_at DESC",
		projectID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []models.Cooperation
	for rows.Next() {
		var c models.Cooperation
		rows.Scan(&c.ID, &c.ProjectID, &c.EnterpriseName, &c.ContactPerson, &c.ContactPhone, &c.CooperationType, &c.StartDate, &c.EndDate, &c.Description, &c.Status, &c.CreatedAt, &c.ProjectName)
		list = append(list, c)
	}
	return list, nil
}

func GetCooperationByID(id int64) (*models.Cooperation, error) {
	row := config.DB.QueryRow(
		"SELECT c.id, c.project_id, c.enterprise_name, c.contact_person, c.contact_phone, c.cooperation_type, c.start_date, c.end_date, c.description, c.status, c.created_at, p.name FROM cooperations c LEFT JOIN projects p ON c.project_id = p.id WHERE c.id = ?",
		id,
	)
	var c models.Cooperation
	err := row.Scan(&c.ID, &c.ProjectID, &c.EnterpriseName, &c.ContactPerson, &c.ContactPhone, &c.CooperationType, &c.StartDate, &c.EndDate, &c.Description, &c.Status, &c.CreatedAt, &c.ProjectName)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func CreateCooperation(projectID int64, enterpriseName, contactPerson, contactPhone, coopType, startDate, endDate, description, status string) error {
	_, err := config.DB.Exec(
		"INSERT INTO cooperations (project_id, enterprise_name, contact_person, contact_phone, cooperation_type, start_date, end_date, description, status) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)",
		projectID, enterpriseName, contactPerson, contactPhone, coopType, startDate, endDate, description, status,
	)
	return err
}

func DeleteCooperation(id int64) error {
	_, err := config.DB.Exec("DELETE FROM cooperations WHERE id = ?", id)
	return err
}

func CountCooperations() (int, error) {
	var count int
	err := config.DB.QueryRow("SELECT COUNT(*) FROM cooperations").Scan(&count)
	return count, err
}
