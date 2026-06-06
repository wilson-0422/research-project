package models

type Paper struct {
	ID           int64
	ProjectID    int64
	Title        string
	Authors      string
	Journal      string
	PublishDate  string
	DOI          string
	Status       string
	CreatedAt    string
	ProjectName  string
}
