package storage

import (
	"sync"

	"leave-management-system/models"
)

type Memory struct {
	Mu             sync.RWMutex
	Employees      map[int]models.Employee
	Leaves         map[int]models.Leave
	NextEmployeeID int
	NextLeaveID    int
}

func NewMemory() *Memory {
	return &Memory{
		Employees:      make(map[int]models.Employee),
		Leaves:         make(map[int]models.Leave),
		NextEmployeeID: 1,
		NextLeaveID:    1,
	}
}
