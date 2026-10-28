package handlers

import "database/sql"

// Declared ONLY ONCE in the entire `handlers` package
type Handler struct {
	DB *sql.DB
}

func New(db *sql.DB) *Handler {
	return &Handler{DB: db}
}
