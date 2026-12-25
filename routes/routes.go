package routes

import (
	"leave-management-system/handlers"
	"leave-management-system/services"
	"leave-management-system/storage"
	"net/http"
)

func RegisterRoutes(store *storage.Memory) *http.ServeMux {
	mux := http.NewServeMux()
	e := handlers.EmployeeHandler{Service: services.EmployeeService{Store: store}}
	l := handlers.LeaveHandler{Service: services.LeaveService{Store: store}}
	mux.HandleFunc("POST /employees", e.Create)
	mux.HandleFunc("GET /employees", e.List)
	mux.HandleFunc("POST /leaves", l.Apply)
	mux.HandleFunc("GET /leaves", l.List)
	mux.HandleFunc("GET /leaves/{id}", l.Get)
	mux.HandleFunc("PATCH /leaves/{id}/status", l.UpdateStatus)
	mux.HandleFunc("DELETE /leaves/{id}", l.Delete)

	return mux

}



