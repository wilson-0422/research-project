package models

type Experiment struct {
	ID          int64
	ProjectID   int64
	Name        string
	Description string
	Researcher  string
	Date        string
	Results     string
	Status      string
	CreatedAt   string
	ProjectName string
}
