package handlers

import (
	"errors"
	"leave-management-system/models"
	"leave-management-system/services"
	"leave-management-system/utils"
	"net/http"
	"strconv"
)

type LeaveHandler struct{ Service services.LeaveService }

func leaveID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		utils.Error(w, 400, "invalid leave ID")
		return 0, false
	}
	return id, true
}
func leaveError(w http.ResponseWriter, err error) {
	if errors.Is(err, services.ErrNotFound) {
		utils.Error(w, 404, err.Error())
	} else {
		utils.Error(w, 400, err.Error())
	}
}
func (h LeaveHandler) Apply(w http.ResponseWriter, r *http.Request) {
	var l models.Leave
	if err := utils.Decode(w, r, &l); err != nil {
		utils.Error(w, 400, "invalid JSON")
		return
	}
	result, err := h.Service.Apply(l)
	if err != nil {
		leaveError(w, err)
		return
	}
	utils.JSON(w, 201, result)
}
func (h LeaveHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := leaveID(w, r)
	if !ok {
		return
	}
	l, err := h.Service.Get(id)
	if err != nil {
		leaveError(w, err)
		return
	}
	utils.JSON(w, 200, l)
}
func (h LeaveHandler) List(w http.ResponseWriter, r *http.Request) {
	utils.JSON(w, 200, h.Service.List())
}
func (h LeaveHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	id, ok := leaveID(w, r)
	if !ok {
		return
	}
	var body struct {
		Status string `json:"status"`
	}
	if err := utils.Decode(w, r, &body); err != nil {
		utils.Error(w, 400, "invalid JSON")
		return
	}
	l, err := h.Service.UpdateStatus(id, body.Status)
	if err != nil {
		leaveError(w, err)
		return
	}
	utils.JSON(w, 200, l)
}
func (h LeaveHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := leaveID(w, r)
	if !ok {
		return
	}
	if err := h.Service.Delete(id); err != nil {
		leaveError(w, err)
		return
	}
	utils.JSON(w, 200, map[string]string{"message": "leave request deleted"})
}
