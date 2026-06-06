package models

type Patent struct {
	ID              int64
	ProjectID       int64
	Name            string
	Type            string
	Inventors       string
	ApplicationDate string
	ApplicationNo   string
	Status          string
	CreatedAt       string
	ProjectName     string
}
