package handlers

import (
	"leave-management-system/models"
	"leave-management-system/services"
	"leave-management-system/utils"
	"net/http"
)

type EmployeeHandler struct {
	Service services.EmployeeService
}

// Create Employee
// @Summary Create a new employee
// @Description Register an employee in the system
// @Tags Employees
// @Accept json
// @Produce json
// @Param employee body models.Employee true "Employee details"
// @Success 201 {object} models.Employee
// @Failure 400 {object} map[string]string
// @Router /employees [post]
func (h EmployeeHandler) Create(w http.ResponseWriter, r *http.Request) {

	var e models.Employee

	if err := utils.Decode(w, r, &e); err != nil {
		utils.Error(w, 400, "invalid JSON")
		return
	}

	result, err := h.Service.Create(e)

	if err != nil {
		utils.Error(w, 400, err.Error())
		return
	}

	utils.JSON(w, 201, result)
}

// List Employees
// @Summary Get all employees
// @Description Retrieve all registered employees
// @Tags Employees
// @Produce json
// @Success 200 {array} models.Employee
// @Router /employees [get]
func (h EmployeeHandler) List(w http.ResponseWriter, r *http.Request) {

	result := h.Service.List()

	utils.JSON(w, 200, result)
}
