package routes

import (
	"net/http"

	"leave-management-system/handlers"
	"leave-management-system/services"
	"leave-management-system/storage"

	httpSwagger "github.com/swaggo/http-swagger/v2"
)

func RegisterRoutes(store *storage.Memory) *http.ServeMux {

	mux := http.NewServeMux()

	// Initialize Employee Handler
	e := handlers.EmployeeHandler{
		Service: services.EmployeeService{
			Store: store,
		},
	}

	// Initialize Leave Handler
	l := handlers.LeaveHandler{
		Service: services.LeaveService{
			Store: store,
		},
	}

	// ==========================
	// EMPLOYEE ROUTES
	// ==========================

	// POST - Create Employee
	mux.HandleFunc("POST /employees", e.Create)

	// GET ALL - Retrieve All Employees
	mux.HandleFunc("GET /employees", e.GetAll)

	// GET BY ID - Retrieve Specific Employee
	mux.HandleFunc("GET /employees/{id}", e.Get)

	// PATCH - Update Employee
	mux.HandleFunc("PATCH /employees/{id}", e.Update)

	// DELETE - Delete Employee
	mux.HandleFunc("DELETE /employees/{id}", e.Delete)

	// ==========================
	// LEAVE ROUTES
	// ==========================

	// POST - Apply Leave
	mux.HandleFunc("POST /leaves", l.Apply)

	// GET ALL - Retrieve All Leaves
	mux.HandleFunc("GET /leaves", l.GetAll)

	// GET BY ID - Retrieve Specific Leave
	mux.HandleFunc("GET /leaves/{id}", l.Get)

	// PATCH - Update Leave Status
	mux.HandleFunc("PATCH /leaves/{id}/status", l.UpdateStatus)

	// DELETE - Delete Leave
	mux.HandleFunc("DELETE /leaves/{id}", l.Delete)

	// ==========================
	// SWAGGER UI
	// ==========================

	mux.HandleFunc(
		"GET /swagger/",
		httpSwagger.Handler(
			httpSwagger.URL("/swagger/doc.json"),
		),
	)

	return mux
}
