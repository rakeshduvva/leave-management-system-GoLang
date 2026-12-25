package main

import (
	"leave-management-system/routes"
	"leave-management-system/storage"
	"log"
	"net/http"
	"time"
)

func main() {
	server := &http.Server{Addr: "localhost:8080", Handler: routes.RegisterRoutes(storage.NewMemory()), ReadHeaderTimeout: 5 * time.Second}
	log.Println("Server running at http://localhost:8080")
	log.Fatal(server.ListenAndServe())
}
