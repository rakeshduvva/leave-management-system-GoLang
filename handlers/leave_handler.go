package handlers

import (
	"errors"
	"leave-management-system/models"
	"leave-management-system/services"
	"leave-management-system/utils"
	"net/http"
	"strconv"
)

type LeaveHandler struct {
	Service services.LeaveService
}

// Apply Leave
// @Summary Apply for leave
// @Description Create a leave request for an existing employee
// @Tags Leaves
// @Accept json
// @Produce json
// @Param leave body models.Leave true "Leave details"
// @Success 201 {object} models.Leave
// @Failure 400 {object} map[string]string
// @Router /leaves [post]
func (h LeaveHandler) Apply(w http.ResponseWriter, r *http.Request) {

	var l models.Leave

	if err := utils.Decode(w, r, &l); err != nil {
		utils.Error(w, 400, "invalid JSON")
		return
	}

	result, err := h.Service.Apply(l)

	if err != nil {
		utils.Error(w, 400, err.Error())
		return
	}

	utils.JSON(w, 201, result)
}

// Get Specific Leave
// @Summary Get a specific leave request
// @Description Retrieve leave details using leave ID
// @Tags Leaves
// @Produce json
// @Param id path int true "Leave ID"
// @Success 200 {object} models.Leave
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /leaves/{id} [get]
func (h LeaveHandler) Get(w http.ResponseWriter, r *http.Request) {

	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil || id <= 0 {
		utils.Error(w, 400, "invalid leave ID")
		return
	}

	result, err := h.Service.Get(id)

	if errors.Is(err, services.ErrLeaveNotFound) {
		utils.Error(w, 404, err.Error())
		return
	}

	if err != nil {
		utils.Error(w, 500, "internal server error")
		return
	}

	utils.JSON(w, 200, result)
}

// List All Leaves
// @Summary Get all leave requests
// @Description Retrieve all leave requests
// @Tags Leaves
// @Produce json
// @Success 200 {array} models.Leave
// @Router /leaves [get]
func (h LeaveHandler) List(w http.ResponseWriter, r *http.Request) {

	result := h.Service.List()

	utils.JSON(w, 200, result)
}

// "r.PathValue(""id"")"	Extracts the leave ID from the URL
// strconv.Atoi()	Converts the string ID into an integer
// errors.Is()	Checks whether the returned error matches a specific error
// 200	Successful data retrieval
// 201	Successful resource creation
// 400	Invalid request
// 404	Requested resource not found
// 500	Internal server error
