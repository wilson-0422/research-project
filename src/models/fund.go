package models

type Fund struct {
	ID          int64
	ProjectID   int64
	Amount      float64
	Type        string
	Category    string
	Description string
	Date        string
	CreatedAt   string
	ProjectName string
}
