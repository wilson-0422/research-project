package services

import (
	"research-project/src/config"
	"research-project/src/models"
)

func ListExperiments() ([]models.Experiment, error) {
	rows, err := config.DB.Query(
		"SELECT e.id, e.project_id, e.name, e.description, e.researcher, e.date, e.results, e.status, e.created_at, p.name FROM experiments e LEFT JOIN projects p ON e.project_id = p.id ORDER BY e.date DESC",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []models.Experiment
	for rows.Next() {
		var e models.Experiment
		rows.Scan(&e.ID, &e.ProjectID, &e.Name, &e.Description, &e.Researcher, &e.Date, &e.Results, &e.Status, &e.CreatedAt, &e.ProjectName)
		list = append(list, e)
	}
	return list, nil
}

func ListExperimentsByProject(projectID int64) ([]models.Experiment, error) {
	rows, err := config.DB.Query(
		"SELECT e.id, e.project_id, e.name, e.description, e.researcher, e.date, e.results, e.status, e.created_at, p.name FROM experiments e LEFT JOIN projects p ON e.project_id = p.id WHERE e.project_id = ? ORDER BY e.date DESC",
		projectID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []models.Experiment
	for rows.Next() {
		var e models.Experiment
		rows.Scan(&e.ID, &e.ProjectID, &e.Name, &e.Description, &e.Researcher, &e.Date, &e.Results, &e.Status, &e.CreatedAt, &e.ProjectName)
		list = append(list, e)
	}
	return list, nil
}

func GetExperimentByID(id int64) (*models.Experiment, error) {
	row := config.DB.QueryRow(
		"SELECT e.id, e.project_id, e.name, e.description, e.researcher, e.date, e.results, e.status, e.created_at, p.name FROM experiments e LEFT JOIN projects p ON e.project_id = p.id WHERE e.id = ?",
		id,
	)
	var e models.Experiment
	err := row.Scan(&e.ID, &e.ProjectID, &e.Name, &e.Description, &e.Researcher, &e.Date, &e.Results, &e.Status, &e.CreatedAt, &e.ProjectName)
	if err != nil {
		return nil, err
	}
	return &e, nil
}

func CreateExperiment(projectID int64, name, description, researcher, date, results, status string) error {
	_, err := config.DB.Exec(
		"INSERT INTO experiments (project_id, name, description, researcher, date, results, status) VALUES (?, ?, ?, ?, ?, ?, ?)",
		projectID, name, description, researcher, date, results, status,
	)
	return err
}

func DeleteExperiment(id int64) error {
	_, err := config.DB.Exec("DELETE FROM experiments WHERE id = ?", id)
	return err
}

func CountExperiments() (int, error) {
	var count int
	err := config.DB.QueryRow("SELECT COUNT(*) FROM experiments").Scan(&count)
	return count, err
}
