package handlers

import (
	"leave-management-system/models"
	"leave-management-system/services"
	"leave-management-system/utils"
	"net/http"
)

type EmployeeHandler struct{ Service services.EmployeeService }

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
func (h EmployeeHandler) List(w http.ResponseWriter, r *http.Request) {
	utils.JSON(w, 200, h.Service.List())
}
