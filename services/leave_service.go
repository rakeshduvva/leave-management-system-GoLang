package services

import (
	"errors"
	"sort"
	"strings"
	"time"

	"leave-management-system/models"
	"leave-management-system/storage"
)

var ErrLeaveNotFound = errors.New("leave request not found")
var ErrLeaveNotPending = errors.New("leave request is not pending")

type LeaveService struct {
	Store *storage.Memory
}

// POST - Apply Leave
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
	default:
		return l, errors.New("invalid leave type")
	}

	// Validate start date
	startDate, err := time.Parse("2006-01-02", l.StartDate)

	if err != nil {
		return l, errors.New("invalid start date")
	}

	// Validate end date
	endDate, err := time.Parse("2006-01-02", l.EndDate)

	if err != nil {
		return l, errors.New("invalid end date")
	}

	if endDate.Before(startDate) {
		return l, errors.New("end date cannot be before start date")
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

	// Calculate total leave days
	l.TotalDays = int(endDate.Sub(startDate).Hours()/24) + 1

	// Generate leave ID
	l.ID = s.Store.NextLeaveID
	s.Store.NextLeaveID++

	// Assign default status
	l.Status = "Pending"

	// Store leave
	s.Store.Leaves[l.ID] = l

	return l, nil
}

// GET ALL - Retrieve All Leave Requests
func (s LeaveService) GetAll() []models.Leave {

	s.Store.Mu.RLock()
	defer s.Store.Mu.RUnlock()

	result := make([]models.Leave, 0)

	for _, leave := range s.Store.Leaves {
		result = append(result, leave)
	}

	// Sort leaves by ID
	sort.Slice(result, func(i, j int) bool {
		return result[i].ID < result[j].ID
	})

	return result
}

// GET BY ID - Retrieve Specific Leave
func (s LeaveService) Get(id int) (models.Leave, error) {

	s.Store.Mu.RLock()
	defer s.Store.Mu.RUnlock()

	leave, exists := s.Store.Leaves[id]

	if !exists {
		return models.Leave{}, ErrLeaveNotFound
	}

	return leave, nil
}

// PATCH - Update Leave Status
func (s LeaveService) UpdateStatus(
	id int,
	status string,
) (models.Leave, error) {

	// Validate new status
	switch status {
	case "Approved", "Rejected":
	default:
		return models.Leave{}, errors.New(
			"status must be Approved or Rejected",
		)
	}

	s.Store.Mu.Lock()
	defer s.Store.Mu.Unlock()

	// Check whether leave exists
	leave, exists := s.Store.Leaves[id]

	if !exists {
		return models.Leave{}, ErrLeaveNotFound
	}

	// Allow updates only for Pending requests
	if leave.Status != "Pending" {
		return models.Leave{}, ErrLeaveNotPending
	}

	// Update status
	leave.Status = status

	// Save updated leave
	s.Store.Leaves[id] = leave

	return leave, nil
}

// DELETE - Delete Leave
func (s LeaveService) Delete(id int) error {

	s.Store.Mu.Lock()
	defer s.Store.Mu.Unlock()

	// Check whether leave exists
	leave, exists := s.Store.Leaves[id]

	if !exists {
		return ErrLeaveNotFound
	}

	// Allow deletion only for Pending requests
	if leave.Status != "Pending" {
		return ErrLeaveNotPending
	}

	// Delete leave from map
	delete(s.Store.Leaves, id)

	return nil
}
