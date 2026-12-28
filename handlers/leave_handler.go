package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"leave-management-system/models"
	"leave-management-system/services"
	"leave-management-system/utils"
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

// Update Leave Status
// @Summary Approve or reject a leave request
// @Description Update the status of a pending leave request
// @Tags Leaves
// @Accept json
// @Produce json
// @Param id path int true "Leave ID"
// @Param status body models.UpdateStatusRequest true "New leave status"
// @Success 200 {object} models.Leave
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Router /leaves/{id}/status [patch]
func (h LeaveHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {

	// Extract leave ID
	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil || id <= 0 {
		utils.Error(w, 400, "invalid leave ID")
		return
	}

	// Decode request body
	var req models.UpdateStatusRequest

	if err := utils.Decode(w, r, &req); err != nil {
		utils.Error(w, 400, "invalid JSON")
		return
	}

	// Call service
	result, err := h.Service.UpdateStatus(id, req.Status)

	if errors.Is(err, services.ErrLeaveNotFound) {
		utils.Error(w, 404, err.Error())
		return
	}

	if errors.Is(err, services.ErrLeaveNotPending) {
		utils.Error(w, 409, err.Error())
		return
	}

	if err != nil {
		utils.Error(w, 400, err.Error())
		return
	}

	utils.JSON(w, 200, result)
}

// Delete Leave
// @Summary Delete a leave request
// @Description Delete a pending leave request
// @Tags Leaves
// @Produce json
// @Param id path int true "Leave ID"
// @Success 204 "Leave deleted successfully"
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /leaves/{id} [delete]
func (h LeaveHandler) Delete(w http.ResponseWriter, r *http.Request) {

	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil || id <= 0 {
		utils.Error(w, 400, "invalid leave ID")
		return
	}

	err = h.Service.Delete(id)

	if errors.Is(err, services.ErrLeaveNotFound) {
		utils.Error(w, 404, err.Error())
		return
	}

	if errors.Is(err, services.ErrLeaveNotPending) {
		utils.Error(w, 409, err.Error())
		return
	}

	if err != nil {
		utils.Error(w, 500, "internal server error")
		return
	}

	// Return 204 No Content
	w.WriteHeader(http.StatusNoContent)
}
