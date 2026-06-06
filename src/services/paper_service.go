package services

import (
	"research-project/src/config"
	"research-project/src/models"
)

func ListPapers() ([]models.Paper, error) {
	rows, err := config.DB.Query(
		"SELECT p.id, p.project_id, p.title, p.authors, p.journal, p.publish_date, p.doi, p.status, p.created_at, pr.name FROM papers p LEFT JOIN projects pr ON p.project_id = pr.id ORDER BY p.created_at DESC",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []models.Paper
	for rows.Next() {
		var p models.Paper
		rows.Scan(&p.ID, &p.ProjectID, &p.Title, &p.Authors, &p.Journal, &p.PublishDate, &p.DOI, &p.Status, &p.CreatedAt, &p.ProjectName)
		list = append(list, p)
	}
	return list, nil
}

func ListPapersByProject(projectID int64) ([]models.Paper, error) {
	rows, err := config.DB.Query(
		"SELECT p.id, p.project_id, p.title, p.authors, p.journal, p.publish_date, p.doi, p.status, p.created_at, pr.name FROM papers p LEFT JOIN projects pr ON p.project_id = pr.id WHERE p.project_id = ? ORDER BY p.created_at DESC",
		projectID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []models.Paper
	for rows.Next() {
		var p models.Paper
		rows.Scan(&p.ID, &p.ProjectID, &p.Title, &p.Authors, &p.Journal, &p.PublishDate, &p.DOI, &p.Status, &p.CreatedAt, &p.ProjectName)
		list = append(list, p)
	}
	return list, nil
}

func GetPaperByID(id int64) (*models.Paper, error) {
	row := config.DB.QueryRow(
		"SELECT p.id, p.project_id, p.title, p.authors, p.journal, p.publish_date, p.doi, p.status, p.created_at, pr.name FROM papers p LEFT JOIN projects pr ON p.project_id = pr.id WHERE p.id = ?",
		id,
	)
	var p models.Paper
	err := row.Scan(&p.ID, &p.ProjectID, &p.Title, &p.Authors, &p.Journal, &p.PublishDate, &p.DOI, &p.Status, &p.CreatedAt, &p.ProjectName)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func CreatePaper(projectID int64, title, authors, journal, publishDate, doi, status string) error {
	_, err := config.DB.Exec(
		"INSERT INTO papers (project_id, title, authors, journal, publish_date, doi, status) VALUES (?, ?, ?, ?, ?, ?, ?)",
		projectID, title, authors, journal, publishDate, doi, status,
	)
	return err
}

func DeletePaper(id int64) error {
	_, err := config.DB.Exec("DELETE FROM papers WHERE id = ?", id)
	return err
}

func CountPapers() (int, error) {
	var count int
	err := config.DB.QueryRow("SELECT COUNT(*) FROM papers").Scan(&count)
	return count, err
}
