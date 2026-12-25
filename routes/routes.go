package routes

import (
	"leave-management-system/handlers"
	"leave-management-system/services"
	"leave-management-system/storage"
	"net/http"
)

func RegisterRoutes(store *storage.Memory) *http.ServeMux {

	mux := http.NewServeMux()

	// Employee handler initialization
	e := handlers.EmployeeHandler{
		Service: services.EmployeeService{
			Store: store,
		},
	}

	// Leave handler initialization
	l := handlers.LeaveHandler{
		Service: services.LeaveService{
			Store: store,
		},
	}

	// POST Requests
	mux.HandleFunc("POST /employees", e.Create)
	mux.HandleFunc("POST /leaves", l.Apply)

	// GET Requests
	mux.HandleFunc("GET /employees", e.List)
	mux.HandleFunc("GET /leaves", l.List)
	mux.HandleFunc("GET /leaves/{id}", l.Get)

	return mux
}
