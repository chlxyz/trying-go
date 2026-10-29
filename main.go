package main

import (
	"github.com/chlxyz/trying-go/internal/db"
	"github.com/chlxyz/trying-go/internal/handlers"
	"log"
	"net/http"
)

func main() {
	database, err := db.Connect("root", "", "localhost", "3306", "f1_2026")

	if err != nil {
		log.Fatalf("Error connecting to the database: %v", err)
	}
	defer database.Close()

	log.Println("Connected to the database successfully")

	mux := http.NewServeMux()
	h := handlers.Handler{DB: database}

	mux.HandleFunc("GET /api/drivers", h.GetDriverStandings)
	mux.HandleFunc("GET /api/constructors", h.GetConstructorStandings)
	mux.HandleFunc("GET /api/driver-detail", h.GetDriverDetail)
	mux.HandleFunc("GET /api/constructor-detail", h.GetConstructorDetail)

	log.Println("Server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
