package main

import (
	"database/sql"
	"github.com/chlxyz/trying-go/internal/db"
	"github.com/chlxyz/trying-go/internal/handlers"
	"github.com/chlxyz/trying-go/internal/store"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	database, err := db.Connect(
		env("DB_USER", "root"),
		env("DB_PASS", ""),
		env("DB_HOST", "localhost"),
		env("DB_PORT", "3306"),
		env("DB_NAME", "f1_2026"),
	)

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
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	go syncFromJolpica(database)

	log.Println("Server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

// env reads a deployment setting, falling back to the local dev default.
func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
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
