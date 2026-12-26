
package routes

import (
	"leave-management-system/handlers"
	"leave-management-system/services"
	"leave-management-system/storage"
	"net/http"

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

	// POST Requests
	mux.HandleFunc("POST /employees", e.Create)
	mux.HandleFunc("POST /leaves", l.Apply)

	// GET Requests
	mux.HandleFunc("GET /employees", e.List)
	mux.HandleFunc("GET /leaves", l.List)
	mux.HandleFunc("GET /leaves/{id}", l.Get)

	// Swagger UI
	mux.HandleFunc(
		"GET /swagger/",
		httpSwagger.Handler(
			httpSwagger.URL("/swagger/doc.json"),
		),
	)

	return mux
}
