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

func (h Handler) GetDriverDetail(w http.ResponseWriter, r *http.Request) {
	standings, err := store.GetDriverDetail(h.DB, r.URL.Query().Get("driver_name"))
	if err != nil {
		log.Printf("drivers: %v", err)
		http.Error(w, "failed to load driver detail", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(standings); err != nil {
		log.Printf("drivers encode: %v", err)
	}
}

func (h Handler) GetConstructorDetail(w http.ResponseWriter, r *http.Request) {
	standings, err := store.GetConstructorDetail(h.DB, r.URL.Query().Get("constructor_name"))
	if err != nil {
		log.Printf("constructors: %v", err)
		http.Error(w, "failed to load constructor detail", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(standings); err != nil {
		log.Printf("drivers encode: %v", err)
	}
}

// func (h Handler) GetConstructorDetail(w http.ResponseWriter, r *http.Request) {
// 	standings, err := store.GetConstructorDetail(h.DB, r.URL.Query().Get("search"))
// 	if err != nil {
// 		log.Printf("constructors: %v", err)
// 		http.Error(w, "failed to load constructor detail", http.StatusInternalServerError)
// 		return
// 	}

// 	w.Header().Set("Content-Type", "application/json")
// 	if err := json.NewEncoder(w).Encode(standings); err != nil {
// 		log.Printf("constructors encode: %v", err)
// 	}
// }
