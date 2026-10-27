package models

import "time"

// type DriverStanding struct {
// 	Position     int    `json:"position"`
// 	DriverCode   string `json:"driver_code"`
// 	Driver       string `json:"driver"`
// 	DriverNumber int    `json:"driver_number"`
// 	Points       int    `json:"points"`
// 	Team         string `json:"team"`
// 	Wins         int    `json:"wins"`
// }

// type ConstructorStanding struct {
// 	Position int    `json:"position"`
// 	Team     string `json:"team"`
// 	Points   int    `json:"points"`
// 	Wins     int    `json:"wins"`
// }

// Team represents a constructor participating in the 2026 championship.
type Team struct {
	ID                uint      `db:"id" json:"id"`
	Name              string    `db:"name" json:"name"`
	Slug              string    `db:"slug" json:"slug"`
	PowerUnitSupplier string    `db:"power_unit_supplier" json:"power_unit_supplier"`
	BaseCountry       string    `db:"base_country" json:"base_country"`
	ColorHex          string    `db:"color_hex" json:"color_hex"`
	CreatedAt         time.Time `db:"created_at" json:"created_at"`
	UpdatedAt         time.Time `db:"updated_at" json:"updated_at"`
}

// Driver represents an active or reserve driver on the grid.
type Driver struct {
	ID              uint      `db:"id" json:"id"`
	PermanentNumber int       `db:"permanent_number" json:"permanent_number"`
	DriverCode      string    `db:"driver_code" json:"driver_code"`
	FirstName       string    `db:"first_name" json:"first_name"`
	LastName        string    `db:"last_name" json:"last_name"`
	Nationality     string    `db:"nationality" json:"nationality"`
	TeamID          *uint     `db:"team_id" json:"team_id,omitempty"`
	IsActive        bool      `db:"is_active" json:"is_active"`
	CreatedAt       time.Time `db:"created_at" json:"created_at"`
	UpdatedAt       time.Time `db:"updated_at" json:"updated_at"`

	// Joined fields for API responses
	TeamName string `db:"team_name" json:"team_name,omitempty"`
}

// Circuit represents a Grand Prix venue on the 2026 calendar.
type Circuit struct {
	ID           uint      `db:"id" json:"id"`
	Name         string    `db:"name" json:"name"`
	CircuitCode  string    `db:"circuit_code" json:"circuit_code"`
	Location     string    `db:"location" json:"location"`
	Country      string    `db:"country" json:"country"`
	LengthKM     float64   `db:"length_km" json:"length_km"`
	TotalCorners uint8     `db:"total_corners" json:"total_corners"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
}

// Race represents an individual Grand Prix round.
type Race struct {
	ID          uint      `db:"id" json:"id"`
	SeasonYear  int       `db:"season_year" json:"season_year"`
	RoundNumber int       `db:"round_number" json:"round_number"`
	Name        string    `db:"name" json:"name"`
	CircuitID   uint      `db:"circuit_id" json:"circuit_id"`
	RaceDate    time.Time `db:"race_date" json:"race_date"`
	HasSprint   bool      `db:"has_sprint" json:"has_sprint"`
	Status      string    `db:"status" json:"status"` // 'scheduled', 'in_progress', 'completed', 'cancelled'
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time `db:"updated_at" json:"updated_at"`

	// Joined circuit metadata
	CircuitName string `db:"circuit_name" json:"circuit_name,omitempty"`
}

// RaceResult stores the outcome of a sprint or Grand Prix session.
type RaceResult struct {
	ID               uint64    `db:"id" json:"id"`
	RaceID           uint      `db:"race_id" json:"race_id"`
	DriverID         uint      `db:"driver_id" json:"driver_id"`
	TeamID           uint      `db:"team_id" json:"team_id"`
	SessionType      string    `db:"session_type" json:"session_type"` // 'race' or 'sprint'
	GridPosition     uint8     `db:"grid_position" json:"grid_position"`
	FinishPosition   *uint8    `db:"finish_position" json:"finish_position"` // nil if DNF/DNS/DSQ
	PointsAwarded    float64   `db:"points_awarded" json:"points_awarded"`
	Status           string    `db:"status" json:"status"` // 'finished', 'dnf', 'dns', 'dsq'
	StatusReason     *string   `db:"status_reason" json:"status_reason,omitempty"`
	FastestLap       bool      `db:"fastest_lap" json:"fastest_lap"`
	FastestLapTimeMS *uint32   `db:"fastest_lap_time_ms" json:"fastest_lap_time_ms,omitempty"`
	TotalRaceTimeMS  *uint64   `db:"total_race_time_ms" json:"total_race_time_ms,omitempty"`
	LapsCompleted    uint16    `db:"laps_completed" json:"laps_completed"`
	CreatedAt        time.Time `db:"created_at" json:"created_at"`

	// Joined driver/team details for API endpoints
	DriverCode string `db:"driver_code" json:"driver_code,omitempty"`
	DriverName string `db:"driver_name" json:"driver_name,omitempty"`
	TeamName   string `db:"team_name" json:"team_name,omitempty"`
}

// DriverStanding captures the snapshot of a driver's rank after a given round.
type DriverStanding struct {
	ID          uint      `db:"id" json:"id"`
	DriverID    uint      `db:"driver_id" json:"driver_id"`
	AfterRaceID uint      `db:"after_race_id" json:"after_race_id"`
	Position    uint8     `db:"position" json:"position"`
	Points      float64   `db:"points" json:"points"`
	Wins        uint8     `db:"wins" json:"wins"`
	UpdatedAt   time.Time `db:"updated_at" json:"updated_at"`

	// Joined presentation fields
	DriverCode   string `db:"driver_code" json:"driver_code,omitempty"`
	FullName     string `db:"full_name" json:"full_name,omitempty"`
	TeamName     string `db:"team_name" json:"team_name,omitempty"`
	DriverNumber int    `db:"driver_number" json:"driver_number,omitempty"`
}

// ConstructorStanding captures the snapshot of a team's rank after a given round.
type ConstructorStanding struct {
	ID          uint      `db:"id" json:"id"`
	TeamID      uint      `db:"team_id" json:"team_id"`
	AfterRaceID uint      `db:"after_race_id" json:"after_race_id"`
	Position    uint8     `db:"position" json:"position"`
	Points      float64   `db:"points" json:"points"`
	Wins        uint8     `db:"wins" json:"wins"`
	UpdatedAt   time.Time `db:"updated_at" json:"updated_at"`

	// Joined presentation fields
	TeamName          string `db:"team_name" json:"team_name,omitempty"`
	PowerUnitSupplier string `db:"power_unit_supplier" json:"power_unit_supplier,omitempty"`
}

// LapTelemetry records individual lap sector splits and 2026 Manual Override status.
type LapTelemetry struct {
	ID                   uint64    `db:"id" json:"id"`
	RaceID               uint      `db:"race_id" json:"race_id"`
	DriverID             uint      `db:"driver_id" json:"driver_id"`
	LapNumber            uint16    `db:"lap_number" json:"lap_number"`
	LapTimeMS            uint32    `db:"lap_time_ms" json:"lap_time_ms"`
	Sector1MS            uint32    `db:"sector_1_ms" json:"sector_1_ms"`
	Sector2MS            uint32    `db:"sector_2_ms" json:"sector_2_ms"`
	Sector3MS            uint32    `db:"sector_3_ms" json:"sector_3_ms"`
	TireCompound         string    `db:"tire_compound" json:"tire_compound"`
	ManualOverrideActive bool      `db:"manual_override_active" json:"manual_override_active"`
	CreatedAt            time.Time `db:"created_at" json:"created_at"`
}
