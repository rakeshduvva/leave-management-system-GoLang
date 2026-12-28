package models

type Leave struct {
	ID         int    `json:"id"`
	EmployeeID int    `json:"employee_id"`
	LeaveType  string `json:"leave_type"`
	StartDate  string `json:"start_date"`
	EndDate    string `json:"end_date"`
	Reason     string `json:"reason"`
	TotalDays  int    `json:"total_days"`
	Status     string `json:"status"`
}

// Request body for PATCH
type UpdateStatusRequest struct {
	Status string `json:"status" example:"Approved" enums:"Approved,Rejected"`
}
