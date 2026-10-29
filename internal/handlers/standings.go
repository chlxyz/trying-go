package handlers

import (
	// "database/sql"
	"encoding/json"
	"github.com/chlxyz/trying-go/internal/store"
	"log"
	"net/http"
)

// type Handler struct {
// 	DB *sql.DB
// }

func (h Handler) GetDriverStandings(w http.ResponseWriter, r *http.Request) {
	standings, err := store.GetDriverStandings(h.DB, r.URL.Query().Get("search"))
	if err != nil {
		log.Printf("drivers: %v", err)
		http.Error(w, "failed to load driver standings", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(standings); err != nil {
		log.Printf("drivers encode: %v", err)
	}
}

func (h Handler) GetConstructorStandings(w http.ResponseWriter, r *http.Request) {
	standings, err := store.GetConstructorStandings(h.DB, r.URL.Query().Get("search"))
	if err != nil {
		log.Printf("constructors: %v", err)
		http.Error(w, "failed to load constructor standings", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(standings); err != nil {
		log.Printf("constructors encode: %v", err)
	}
}
