// cmd/api/main.go
package main

import (
	"log"
	"os"
)

// @title Hotel Reservation API
// @version 1.0
// @description A comprehensive hotel reservation REST API built with Go and Echo Framework
// @host localhost:8080
// @BasePath /api/v1
func main() {
	log.Println("Starting Hotel Reservation API...")

	// We'll add more initialization code in upcoming sections
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server will start on port %s", port)
}
