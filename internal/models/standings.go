package models

type DriverStanding struct {
	Position     int    `json:"position"`
	DriverCode   string `json:"driver_code"`
	Driver       string `json:"driver"`
	DriverNumber int    `json:"driver_number"`
	Points       int    `json:"points"`
	Team         string `json:"team"`
	Wins         int    `json:"wins"`
}

type ConstructorStanding struct {
	Position int    `json:"position"`
	Team     string `json:"team"`
	Points   int    `json:"points"`
	Wins     int    `json:"wins"`
}
