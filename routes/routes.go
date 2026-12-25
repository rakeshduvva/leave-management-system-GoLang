package routes

import (
	"leave-management-system/handlers"
	"leave-management-system/services"
	"leave-management-system/storage"
	"net/http"
)

func RegisterRoutes(store *storage.Memory) *http.ServeMux {

	mux := http.NewServeMux()

	e := handlers.EmployeeHandler{
		Service: services.EmployeeService{
			Store: store,
		},
	}

	mux.HandleFunc("POST /employees", e.Create)

	return mux
}
