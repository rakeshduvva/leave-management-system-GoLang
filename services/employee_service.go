package services

import (
	"errors"
	"leave-management-system/models"
	"leave-management-system/storage"
	"strings"
	"time"
)

type EmployeeService struct {
	Store *storage.Memory
}

func (s EmployeeService) Create(e models.Employee) (models.Employee, error) {

	// Validate name and email
	if strings.TrimSpace(e.Name) == "" {
		return e, errors.New("name is required")
	}

	if strings.TrimSpace(e.Email) == "" {
		return e, errors.New("email is required")
	}

	// Validate role
	if strings.TrimSpace(e.Role) == "" {
		return e, errors.New("role is required")
	}

	// Validate department
	if strings.TrimSpace(e.Department) == "" {
		return e, errors.New("department is required")
	}

	// Validate location
	if strings.TrimSpace(e.Location) == "" {
		return e, errors.New("location is required")
	}

	// Validate employment type
	if strings.TrimSpace(e.EmploymentType) == "" {
		return e, errors.New("employment type is required")
	}

	// Validate joining date
	joiningDate, err := time.Parse(
		"2006-01-02",
		e.JoiningDate,
	)

	if err != nil {
		return e, errors.New(
			"joining date must be in YYYY-MM-DD format",
		)
	}

	if joiningDate.After(time.Now()) {
		return e, errors.New(
			"joining date cannot be in the future",
		)
	}

	// Acquire write lock
	s.Store.Mu.Lock()
	defer s.Store.Mu.Unlock()

	// Generate employee ID
	e.ID = s.Store.NextEmployeeID
	s.Store.NextEmployeeID++

	// Store employee in memory
	s.Store.Employees[e.ID] = e

	// Return created employee
	return e, nil
}
