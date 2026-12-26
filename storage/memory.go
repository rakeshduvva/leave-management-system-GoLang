package storage

import (
	"leave-management-system/models"
	"sync"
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
