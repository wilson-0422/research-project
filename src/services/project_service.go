package services

import (
	"research-project/src/config"
	"research-project/src/models"
)

func ListProjects() ([]models.Project, error) {
	rows, err := config.DB.Query(
		"SELECT id, name, description, principal_investigator, department, status, start_date, end_date, budget, created_at, updated_at FROM projects ORDER BY created_at DESC",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []models.Project
	for rows.Next() {
		var p models.Project
		rows.Scan(&p.ID, &p.Name, &p.Description, &p.PrincipalInvestigator, &p.Department, &p.Status, &p.StartDate, &p.EndDate, &p.Budget, &p.CreatedAt, &p.UpdatedAt)
		list = append(list, p)
	}
	return list, nil
}

func GetProjectByID(id int64) (*models.Project, error) {
	row := config.DB.QueryRow(
		"SELECT id, name, description, principal_investigator, department, status, start_date, end_date, budget, created_at, updated_at FROM projects WHERE id = ?",
		id,
	)
	var p models.Project
	err := row.Scan(&p.ID, &p.Name, &p.Description, &p.PrincipalInvestigator, &p.Department, &p.Status, &p.StartDate, &p.EndDate, &p.Budget, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func CreateProject(name, description, pi, department, status, startDate, endDate string, budget float64) error {
	_, err := config.DB.Exec(
		"INSERT INTO projects (name, description, principal_investigator, department, status, start_date, end_date, budget) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
		name, description, pi, department, status, startDate, endDate, budget,
	)
	return err
}

func UpdateProject(id int64, name, description, pi, department, status, startDate, endDate string, budget float64) error {
	_, err := config.DB.Exec(
		"UPDATE projects SET name=?, description=?, principal_investigator=?, department=?, status=?, start_date=?, end_date=?, budget=?, updated_at=CURRENT_TIMESTAMP WHERE id=?",
		name, description, pi, department, status, startDate, endDate, budget, id,
	)
	return err
}

func DeleteProject(id int64) error {
	_, err := config.DB.Exec("DELETE FROM projects WHERE id = ?", id)
	return err
}

func CountProjects() (int, error) {
	var count int
	err := config.DB.QueryRow("SELECT COUNT(*) FROM projects").Scan(&count)
	return count, err
}

func CountProjectsByStatus(status string) (int, error) {
	var count int
	err := config.DB.QueryRow("SELECT COUNT(*) FROM projects WHERE status = ?", status).Scan(&count)
	return count, err
}

func CountProjectsByDepartment(dept string) (int, error) {
	var count int
	err := config.DB.QueryRow("SELECT COUNT(*) FROM projects WHERE department = ?", dept).Scan(&count)
	return count, err
}

func GetDepartments() ([]string, error) {
	rows, err := config.DB.Query("SELECT DISTINCT department FROM projects WHERE department != ''")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []string
	for rows.Next() {
		var d string
		rows.Scan(&d)
		list = append(list, d)
	}
	return list, nil
}
