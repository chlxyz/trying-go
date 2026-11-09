package main

import (
	"database/sql"
	"github.com/chlxyz/trying-go/internal/db"
	"github.com/chlxyz/trying-go/internal/handlers"
	"github.com/chlxyz/trying-go/internal/store"
	"log"
	"net/http"
	"time"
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

	go syncFromJolpica(database)

	log.Println("Server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

// syncFromJolpica refreshes standings every six hours and title counts once per
// season, so a race weekend needs no manual update.
func syncFromJolpica(database *sql.DB) {
	for {
		year := time.Now().Year()
		if err := store.SyncSeason(database, year); err != nil {
			log.Printf("standings sync: %v", err)
		}
		if err := store.SyncTitles(database); err != nil {
			log.Printf("titles sync: %v", err)
		}
		time.Sleep(6 * time.Hour)
	}
}
