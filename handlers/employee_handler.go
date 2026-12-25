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

func (h EmployeeHandler) Create(w http.ResponseWriter, r *http.Request) {

	// Declare employee structure
	var e models.Employee

	// Decode incoming JSON into employee struct
	if err := utils.Decode(w, r, &e); err != nil {
		utils.Error(w, 400, "invalid JSON")
		return
	}

	// Call employee service
	result, err := h.Service.Create(e)

	// Handle validation errors
	if err != nil {
		utils.Error(w, 400, err.Error())
		return
	}

	// Return successfully created employee
	utils.JSON(w, 201, result)
}
