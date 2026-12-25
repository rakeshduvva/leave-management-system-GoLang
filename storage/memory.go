package storage

import (
	"leave-management-system/models"
	"sync"
)

type Memory struct {
	Mu             sync.RWMutex
	Employees      map[int]models.Employee
	NextEmployeeID int
}

func NewMemory() *Memory {
	return &Memory{
		Employees:      make(map[int]models.Employee),
		NextEmployeeID: 1,
	}
}
