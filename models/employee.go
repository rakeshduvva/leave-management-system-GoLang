package models

type Employee struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	Email          string `json:"email"`
	Role           string `json:"role"`
	Department     string `json:"department"`
	JoiningDate    string `json:"joining_date"`
	Location       string `json:"location"`
	EmploymentType string `json:"employment_type"`
}
