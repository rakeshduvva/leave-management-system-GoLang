package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"leave-management-system/models"
	"leave-management-system/services"
	"leave-management-system/utils"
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
// @Failure 409 {object} map[string]string
// @Router /employees [post]
func (h EmployeeHandler) Create(w http.ResponseWriter, r *http.Request) {

	var e models.Employee

	if err := utils.Decode(w, r, &e); err != nil {
		utils.Error(w, 400, "invalid JSON")
		return
	}

	result, err := h.Service.Create(e)

	if errors.Is(err, services.ErrDuplicateEmail) {
		utils.Error(w, 409, err.Error())
		return
	}

	if err != nil {
		utils.Error(w, 400, err.Error())
		return
	}

	utils.JSON(w, 201, result)
}

// Get All Employees
// @Summary Get all employees
// @Description Retrieve all registered employees
// @Tags Employees
// @Produce json
// @Success 200 {array} models.Employee
// @Router /employees [get]
func (h EmployeeHandler) GetAll(w http.ResponseWriter, r *http.Request) {

	result := h.Service.GetAll()

	utils.JSON(w, 200, result)
}

// Get Employee By ID
// @Summary Get employee by ID
// @Description Retrieve a specific employee using employee ID
// @Tags Employees
// @Produce json
// @Param id path int true "Employee ID"
// @Success 200 {object} models.Employee
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /employees/{id} [get]
func (h EmployeeHandler) Get(w http.ResponseWriter, r *http.Request) {

	// Extract employee ID from URL
	id, err := strconv.Atoi(r.PathValue("id"))

	// Validate employee ID
	if err != nil || id <= 0 {
		utils.Error(w, 400, "invalid employee ID")
		return
	}

	// Call service
	result, err := h.Service.Get(id)

	if errors.Is(err, services.ErrEmployeeNotFound) {
		utils.Error(w, 404, err.Error())
		return
	}

	if err != nil {
		utils.Error(w, 500, "internal server error")
		return
	}

	utils.JSON(w, 200, result)
}

// Update Employee
// @Summary Update employee details
// @Description Update only the provided employee fields
// @Tags Employees
// @Accept json
// @Produce json
// @Param id path int true "Employee ID"
// @Param employee body models.UpdateEmployeeRequest true "Updated employee details"
// @Success 200 {object} models.Employee
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Router /employees/{id} [patch]
func (h EmployeeHandler) Update(w http.ResponseWriter, r *http.Request) {

	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil || id <= 0 {
		utils.Error(w, 400, "invalid employee ID")
		return
	}

	// Decode request body
	var req models.UpdateEmployeeRequest

	if err := utils.Decode(w, r, &req); err != nil {
		utils.Error(w, 400, "invalid JSON")
		return
	}

	// Call service
	result, err := h.Service.Update(id, req)

	if errors.Is(err, services.ErrEmployeeNotFound) {
		utils.Error(w, 404, err.Error())
		return
	}

	if errors.Is(err, services.ErrDuplicateEmail) {
		utils.Error(w, 409, err.Error())
		return
	}

	if err != nil {
		utils.Error(w, 400, err.Error())
		return
	}

	utils.JSON(w, 200, result)
}

// Delete Employee
// @Summary Delete an employee
// @Description Delete an employee without existing leave requests
// @Tags Employees
// @Produce json
// @Param id path int true "Employee ID"
// @Success 204 "Employee deleted successfully"
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /employees/{id} [delete]
func (h EmployeeHandler) Delete(w http.ResponseWriter, r *http.Request) {

	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil || id <= 0 {
		utils.Error(w, 400, "invalid employee ID")
		return
	}

	err = h.Service.Delete(id)

	if errors.Is(err, services.ErrEmployeeNotFound) {
		utils.Error(w, 404, err.Error())
		return
	}

	if errors.Is(err, services.ErrEmployeeHasLeaves) {
		utils.Error(w, 409, err.Error())
		return
	}

	if err != nil {
		utils.Error(w, 500, "internal server error")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
