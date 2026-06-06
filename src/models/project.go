package models

type Project struct {
	ID                  int64
	Name                string
	Description         string
	PrincipalInvestigator string
	Department          string
	Status              string
	StartDate           string
	EndDate             string
	Budget              float64
	CreatedAt           string
	UpdatedAt           string
}
