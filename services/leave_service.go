package services

import (
	"errors"
	"leave-management-system/models"
	"leave-management-system/storage"
	"sort"
	"strings"
	"time"
)

var ErrNotFound = errors.New("leave request not found")

type LeaveService struct{ Store *storage.Memory }

func (s LeaveService) Apply(l models.Leave) (models.Leave, error) {
	start, e1 := time.Parse("2006-01-02", l.StartDate)
	end, e2 := time.Parse("2006-01-02", l.EndDate)
	if e1 != nil || e2 != nil || end.Before(start) {
		return l, errors.New("invalid dates: use YYYY-MM-DD and end date must not precede start date")
	}
	if strings.TrimSpace(l.Reason) == "" {
		return l, errors.New("reason is required")
	}
	s.Store.Mu.Lock()
	defer s.Store.Mu.Unlock()
	if _, ok := s.Store.Employees[l.EmployeeID]; !ok {
		return l, errors.New("employee not found")
	}
	l.ID = s.Store.NextLeaveID
	s.Store.NextLeaveID++
	l.Status = "Pending"
	s.Store.Leaves[l.ID] = l
	return l, nil
}
func (s LeaveService) Get(id int) (models.Leave, error) {
	s.Store.Mu.RLock()
	defer s.Store.Mu.RUnlock()
	l, ok := s.Store.Leaves[id]
	if !ok {
		return l, ErrNotFound
	}
	return l, nil
}
func (s LeaveService) List() []models.Leave {
	s.Store.Mu.RLock()
	defer s.Store.Mu.RUnlock()
	result := make([]models.Leave, 0)
	for _, l := range s.Store.Leaves {
		result = append(result, l)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result
}
func (s LeaveService) UpdateStatus(id int, status string) (models.Leave, error) {
	s.Store.Mu.Lock()
	defer s.Store.Mu.Unlock()
	l, ok := s.Store.Leaves[id]
	if !ok {
		return l, ErrNotFound
	}
	if status != "Approved" && status != "Rejected" {
		return l, errors.New("status must be Approved or Rejected")
	}
	l.Status = status
	s.Store.Leaves[id] = l
	return l, nil
}
func (s LeaveService) Delete(id int) error {
	s.Store.Mu.Lock()
	defer s.Store.Mu.Unlock()
	if _, ok := s.Store.Leaves[id]; !ok {
		return ErrNotFound
	}
	delete(s.Store.Leaves, id)
	return nil
}
