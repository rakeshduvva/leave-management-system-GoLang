package services

import (
	"errors"
	"leave-management-system/models"
	"leave-management-system/storage"
	"sort"
	"strings"
	"time"
)

type EmployeeService struct {
	Store *storage.Memory
}

// Create Employee - POST
func (s EmployeeService) Create(e models.Employee) (models.Employee, error) {

	if strings.TrimSpace(e.Name) == "" {
		return e, errors.New("name is required")
	}

	if strings.TrimSpace(e.Email) == "" {
		return e, errors.New("email is required")
	}

	if strings.TrimSpace(e.Role) == "" {
		return e, errors.New("role is required")
	}

	if strings.TrimSpace(e.Department) == "" {
		return e, errors.New("department is required")
	}

	if strings.TrimSpace(e.Location) == "" {
		return e, errors.New("location is required")
	}

	if strings.TrimSpace(e.EmploymentType) == "" {
		return e, errors.New("employment type is required")
	}

	joiningDate, err := time.Parse(
		"2006-01-02",
		e.JoiningDate,
	)

	if err != nil {
		return e, errors.New(
			"joining date must be in YYYY-MM-DD format",
		)
	}

	today, _ := time.Parse(
		"2006-01-02",
		time.Now().Format("2006-01-02"),
	)

	if joiningDate.After(today) {
		return e, errors.New(
			"joining date cannot be in the future",
		)
	}

	s.Store.Mu.Lock()
	defer s.Store.Mu.Unlock()

	// Check for duplicate email
	for _, employee := range s.Store.Employees {
		if strings.EqualFold(
			strings.TrimSpace(employee.Email),
			strings.TrimSpace(e.Email),
		) {
			return e, errors.New("employee email already exists")
		}
	}

	// Generate employee ID
	e.ID = s.Store.NextEmployeeID
	s.Store.NextEmployeeID++

	// Store employee
	s.Store.Employees[e.ID] = e

	return e, nil
}

// List Employees - GET
func (s EmployeeService) List() []models.Employee {

	s.Store.Mu.RLock()
	defer s.Store.Mu.RUnlock()

	result := make([]models.Employee, 0)

	for _, e := range s.Store.Employees {
		result = append(result, e)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].ID < result[j].ID
	})

	return result
}
