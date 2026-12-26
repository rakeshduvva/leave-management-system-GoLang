package main

import (
	_ "leave-management-system/docs"
	"leave-management-system/routes"
	"leave-management-system/storage"
	"log"
	"net/http"
	"time"
)

// @title Leave Management System API
// @version 1.0
// @description REST API for Employee and Leave Management System
// @host localhost:8080
// @BasePath /
// @schemes http
func main() {

	store := storage.NewMemory()

	mux := routes.RegisterRoutes(store)

	server := &http.Server{
		Addr:              "localhost:8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("Server running at http://localhost:8080")

	log.Println("Swagger UI: http://localhost:8080/swagger/index.html")

	log.Fatal(server.ListenAndServe())
}
