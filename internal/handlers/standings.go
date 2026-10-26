package handlers

import (
	"encoding/json"
	"lets-go/internal/store"
	"net/http"
)

func GetDriverStandings(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("search")
	standings := store.SearchDrivers(query)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(standings)
}

func GetConstructorStandings(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("search")
	standings := store.SearchConstructors(query)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(standings)
}
