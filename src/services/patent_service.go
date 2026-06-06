package services

import (
	"research-project/src/config"
	"research-project/src/models"
)

func ListPatents() ([]models.Patent, error) {
	rows, err := config.DB.Query(
		"SELECT pt.id, pt.project_id, pt.name, pt.type, pt.inventors, pt.application_date, pt.application_no, pt.status, pt.created_at, pr.name FROM patents pt LEFT JOIN projects pr ON pt.project_id = pr.id ORDER BY pt.created_at DESC",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []models.Patent
	for rows.Next() {
		var p models.Patent
		rows.Scan(&p.ID, &p.ProjectID, &p.Name, &p.Type, &p.Inventors, &p.ApplicationDate, &p.ApplicationNo, &p.Status, &p.CreatedAt, &p.ProjectName)
		list = append(list, p)
	}
	return list, nil
}

func ListPatentsByProject(projectID int64) ([]models.Patent, error) {
	rows, err := config.DB.Query(
		"SELECT pt.id, pt.project_id, pt.name, pt.type, pt.inventors, pt.application_date, pt.application_no, pt.status, pt.created_at, pr.name FROM patents pt LEFT JOIN projects pr ON pt.project_id = pr.id WHERE pt.project_id = ? ORDER BY pt.created_at DESC",
		projectID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []models.Patent
	for rows.Next() {
		var p models.Patent
		rows.Scan(&p.ID, &p.ProjectID, &p.Name, &p.Type, &p.Inventors, &p.ApplicationDate, &p.ApplicationNo, &p.Status, &p.CreatedAt, &p.ProjectName)
		list = append(list, p)
	}
	return list, nil
}

func GetPatentByID(id int64) (*models.Patent, error) {
	row := config.DB.QueryRow(
		"SELECT pt.id, pt.project_id, pt.name, pt.type, pt.inventors, pt.application_date, pt.application_no, pt.status, pt.created_at, pr.name FROM patents pt LEFT JOIN projects pr ON pt.project_id = pr.id WHERE pt.id = ?",
		id,
	)
	var p models.Patent
	err := row.Scan(&p.ID, &p.ProjectID, &p.Name, &p.Type, &p.Inventors, &p.ApplicationDate, &p.ApplicationNo, &p.Status, &p.CreatedAt, &p.ProjectName)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func CreatePatent(projectID int64, name, patentType, inventors, appDate, appNo, status string) error {
	_, err := config.DB.Exec(
		"INSERT INTO patents (project_id, name, type, inventors, application_date, application_no, status) VALUES (?, ?, ?, ?, ?, ?, ?)",
		projectID, name, patentType, inventors, appDate, appNo, status,
	)
	return err
}

func DeletePatent(id int64) error {
	_, err := config.DB.Exec("DELETE FROM patents WHERE id = ?", id)
	return err
}

func CountPatents() (int, error) {
	var count int
	err := config.DB.QueryRow("SELECT COUNT(*) FROM patents").Scan(&count)
	return count, err
}
