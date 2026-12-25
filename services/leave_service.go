package services

import (
	"errors"
	"leave-management-system/models"
	"leave-management-system/storage"
	"sort"
	"strings"
	"time"
)

var ErrLeaveNotFound = errors.New("leave request not found")

type LeaveService struct {
	Store *storage.Memory
}

// Apply Leave - POST
func (s LeaveService) Apply(l models.Leave) (models.Leave, error) {

	if l.EmployeeID <= 0 {
		return l, errors.New("valid employee ID is required")
	}

	if strings.TrimSpace(l.Reason) == "" {
		return l, errors.New("leave reason is required")
	}

	// Validate leave type
	switch l.LeaveType {
	case "Sick Leave", "Casual Leave", "Earned Leave":
		// Valid leave type
	default:
		return l, errors.New("invalid leave type")
	}

	// Validate start date
	startDate, err := time.Parse(
		"2006-01-02",
		l.StartDate,
	)

	if err != nil {
		return l, errors.New("invalid start date")
	}

	// Validate end date
	endDate, err := time.Parse(
		"2006-01-02",
		l.EndDate,
	)

	if err != nil {
		return l, errors.New("invalid end date")
	}

	if endDate.Before(startDate) {
		return l, errors.New(
			"end date cannot be before start date",
		)
	}

	s.Store.Mu.Lock()
	defer s.Store.Mu.Unlock()

	// Check whether employee exists
	employee, exists := s.Store.Employees[l.EmployeeID]

	if !exists {
		return l, errors.New("employee does not exist")
	}

	// Check employee joining date
	joiningDate, err := time.Parse(
		"2006-01-02",
		employee.JoiningDate,
	)

	if err != nil {
		return l, errors.New("invalid employee joining date")
	}

	if startDate.Before(joiningDate) {
		return l, errors.New(
			"leave cannot start before employee joining date",
		)
	}

	// Calculate total calendar days
	l.TotalDays = int(
		endDate.Sub(startDate).Hours()/24,
	) + 1

	// Generate leave ID
	l.ID = s.Store.NextLeaveID
	s.Store.NextLeaveID++

	// Default status
	l.Status = "Pending"

	// Store leave request
	s.Store.Leaves[l.ID] = l

	return l, nil
}

// Get Specific Leave - GET
func (s LeaveService) Get(id int) (models.Leave, error) {

	s.Store.Mu.RLock()
	defer s.Store.Mu.RUnlock()

	leave, exists := s.Store.Leaves[id]

	if !exists {
		return models.Leave{}, ErrLeaveNotFound
	}

	return leave, nil
}

// List All Leaves - GET
func (s LeaveService) List() []models.Leave {

	s.Store.Mu.RLock()
	defer s.Store.Mu.RUnlock()

	result := make([]models.Leave, 0)

	for _, leave := range s.Store.Leaves {
		result = append(result, leave)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].ID < result[j].ID
	})

	return result
}
