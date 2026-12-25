package services

import (
	"errors"
	"leave-management-system/models"
	"leave-management-system/storage"
	"sort"
	"strings"
)

type EmployeeService struct{ Store *storage.Memory }

func (s EmployeeService) Create(e models.Employee) (models.Employee, error) {
	if strings.TrimSpace(e.Name) == "" || strings.TrimSpace(e.Email) == "" {
		return e, errors.New("name and email are required")
	}
	s.Store.Mu.Lock()
	defer s.Store.Mu.Unlock()
	e.ID = s.Store.NextEmployeeID
	s.Store.NextEmployeeID++
	s.Store.Employees[e.ID] = e
	return e, nil
}

func (s EmployeeService) List() []models.Employee {
	s.Store.Mu.RLock()
	defer s.Store.Mu.RUnlock()
	result := make([]models.Employee, 0)
	for _, e := range s.Store.Employees {
		result = append(result, e)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result
}
