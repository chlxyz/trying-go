package main

import (
	"lets-go/internal/handlers"
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/drivers", handlers.GetDriverStandings)
	mux.HandleFunc("GET /api/constructors", handlers.GetConstructorStandings)

	log.Println("Server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
