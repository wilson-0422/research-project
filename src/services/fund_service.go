package services

import (
	"research-project/src/config"
	"research-project/src/models"
)

func ListFunds() ([]models.Fund, error) {
	rows, err := config.DB.Query(
		"SELECT f.id, f.project_id, f.amount, f.type, f.category, f.description, f.date, f.created_at, p.name FROM funds f LEFT JOIN projects p ON f.project_id = p.id ORDER BY f.date DESC",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []models.Fund
	for rows.Next() {
		var f models.Fund
		rows.Scan(&f.ID, &f.ProjectID, &f.Amount, &f.Type, &f.Category, &f.Description, &f.Date, &f.CreatedAt, &f.ProjectName)
		list = append(list, f)
	}
	return list, nil
}

func ListFundsByProject(projectID int64) ([]models.Fund, error) {
	rows, err := config.DB.Query(
		"SELECT f.id, f.project_id, f.amount, f.type, f.category, f.description, f.date, f.created_at, p.name FROM funds f LEFT JOIN projects p ON f.project_id = p.id WHERE f.project_id = ? ORDER BY f.date DESC",
		projectID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []models.Fund
	for rows.Next() {
		var f models.Fund
		rows.Scan(&f.ID, &f.ProjectID, &f.Amount, &f.Type, &f.Category, &f.Description, &f.Date, &f.CreatedAt, &f.ProjectName)
		list = append(list, f)
	}
	return list, nil
}

func GetFundByID(id int64) (*models.Fund, error) {
	row := config.DB.QueryRow(
		"SELECT f.id, f.project_id, f.amount, f.type, f.category, f.description, f.date, f.created_at, p.name FROM funds f LEFT JOIN projects p ON f.project_id = p.id WHERE f.id = ?",
		id,
	)
	var f models.Fund
	err := row.Scan(&f.ID, &f.ProjectID, &f.Amount, &f.Type, &f.Category, &f.Description, &f.Date, &f.CreatedAt, &f.ProjectName)
	if err != nil {
		return nil, err
	}
	return &f, nil
}

func CreateFund(projectID int64, amount float64, fundType, category, description, date string) error {
	_, err := config.DB.Exec(
		"INSERT INTO funds (project_id, amount, type, category, description, date) VALUES (?, ?, ?, ?, ?, ?)",
		projectID, amount, fundType, category, description, date,
	)
	return err
}

func DeleteFund(id int64) error {
	_, err := config.DB.Exec("DELETE FROM funds WHERE id = ?", id)
	return err
}

func GetTotalIncome() (float64, error) {
	var total float64
	err := config.DB.QueryRow("SELECT COALESCE(SUM(amount), 0) FROM funds WHERE type = '收入'").Scan(&total)
	return total, err
}

func GetTotalExpense() (float64, error) {
	var total float64
	err := config.DB.QueryRow("SELECT COALESCE(SUM(amount), 0) FROM funds WHERE type = '支出'").Scan(&total)
	return total, err
}
