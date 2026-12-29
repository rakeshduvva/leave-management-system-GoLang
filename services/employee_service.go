package services

import (
	"errors"
	"sort"
	"strings"
	"time"

	"leave-management-system/models"
	"leave-management-system/storage"
)

var ErrEmployeeNotFound = errors.New("employee not found")
var ErrEmployeeHasLeaves = errors.New("employee has existing leave requests")
var ErrDuplicateEmail = errors.New("employee email already exists")

type EmployeeService struct {
	Store *storage.Memory
}

// Common Employee Validation
func validateEmployee(e models.Employee) error {

	if strings.TrimSpace(e.Name) == "" {
		return errors.New("name is required")
	}

	if strings.TrimSpace(e.Email) == "" {
		return errors.New("email is required")
	}

	if strings.TrimSpace(e.Role) == "" {
		return errors.New("role is required")
	}

	if strings.TrimSpace(e.Department) == "" {
		return errors.New("department is required")
	}

	if strings.TrimSpace(e.Location) == "" {
		return errors.New("location is required")
	}

	if strings.TrimSpace(e.EmploymentType) == "" {
		return errors.New("employment type is required")
	}

	joiningDate, err := time.Parse("2006-01-02", e.JoiningDate)

	if err != nil {
		return errors.New("joining date must be in YYYY-MM-DD format")
	}

	today, _ := time.Parse(
		"2006-01-02",
		time.Now().Format("2006-01-02"),
	)

	if joiningDate.After(today) {
		return errors.New("joining date cannot be in the future")
	}

	return nil
}

// POST - Create Employee
func (s EmployeeService) Create(e models.Employee) (models.Employee, error) {

	if err := validateEmployee(e); err != nil {
		return e, err
	}

	s.Store.Mu.Lock()
	defer s.Store.Mu.Unlock()

	// Check duplicate email
	for _, employee := range s.Store.Employees {

		if strings.EqualFold(
			strings.TrimSpace(employee.Email),
			strings.TrimSpace(e.Email),
		) {
			return e, ErrDuplicateEmail
		}
	}

	// Generate employee ID
	e.ID = s.Store.NextEmployeeID
	s.Store.NextEmployeeID++

	// Store employee
	s.Store.Employees[e.ID] = e

	return e, nil
}

// GET ALL - Retrieve All Employees
func (s EmployeeService) GetAll() []models.Employee {

	s.Store.Mu.RLock()
	defer s.Store.Mu.RUnlock()

	result := make([]models.Employee, 0)

	for _, employee := range s.Store.Employees {
		result = append(result, employee)
	}

	// Sort employees by ID
	sort.Slice(result, func(i, j int) bool {
		return result[i].ID < result[j].ID
	})

	return result
}

// GET BY ID - Retrieve Specific Employee
func (s EmployeeService) Get(id int) (models.Employee, error) {

	s.Store.Mu.RLock()
	defer s.Store.Mu.RUnlock()

	// Find employee using ID
	employee, exists := s.Store.Employees[id]

	if !exists {
		return models.Employee{}, ErrEmployeeNotFound
	}

	return employee, nil
}

// PATCH - Update Employee
func (s EmployeeService) Update(
	id int,
	req models.UpdateEmployeeRequest,
) (models.Employee, error) {

	s.Store.Mu.Lock()
	defer s.Store.Mu.Unlock()

	// Check whether employee exists
	employee, exists := s.Store.Employees[id]

	if !exists {
		return models.Employee{}, ErrEmployeeNotFound
	}

	// Reject empty update request
	if req.Name == nil &&
		req.Email == nil &&
		req.Role == nil &&
		req.Department == nil &&
		req.Location == nil &&
		req.EmploymentType == nil {

		return employee, errors.New("no fields provided for update")
	}

	// Update only provided fields
	if req.Name != nil {
		employee.Name = *req.Name
	}

	if req.Email != nil {
		employee.Email = *req.Email
	}

	if req.Role != nil {
		employee.Role = *req.Role
	}

	if req.Department != nil {
		employee.Department = *req.Department
	}

	if req.Location != nil {
		employee.Location = *req.Location
	}

	if req.EmploymentType != nil {
		employee.EmploymentType = *req.EmploymentType
	}

	// Validate updated employee
	if err := validateEmployee(employee); err != nil {
		return models.Employee{}, err
	}

	// Check duplicate email
	for employeeID, existingEmployee := range s.Store.Employees {

		if employeeID != id &&
			strings.EqualFold(
				strings.TrimSpace(existingEmployee.Email),
				strings.TrimSpace(employee.Email),
			) {

			return models.Employee{}, ErrDuplicateEmail
		}
	}

	// Save updated employee
	s.Store.Employees[id] = employee

	return employee, nil
}

// DELETE - Delete Employee
func (s EmployeeService) Delete(id int) error {

	s.Store.Mu.Lock()
	defer s.Store.Mu.Unlock()

	// Check whether employee exists
	if _, exists := s.Store.Employees[id]; !exists {
		return ErrEmployeeNotFound
	}

	// Prevent deletion if employee has leave records
	for _, leave := range s.Store.Leaves {

		if leave.EmployeeID == id {
			return ErrEmployeeHasLeaves
		}
	}

	// Delete employee from map
	delete(s.Store.Employees, id)

	return nil
}
