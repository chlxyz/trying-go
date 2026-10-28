package models

// import "time"

type DriverDetail struct {
	Name               string  `db:"name" json:"name"`
	Nationality        string  `db:"nationality" json:"nationality"`
	TeamName           string  `db:"team_name" json:"team_name"`
	Points             float32 `db:"points" json:"points"`
	Wins               uint8   `db:"wins" json:"wins"`
	WorldChampionships int     `db:"world_championships" json:"world_championships"`
}

type ConstructorDetail struct {
	Name               string  `db:"name" json:"name"`
	PowerUnitSupplier  string  `db:"power_unit_supplier" json:"power_unit_supplier"`
	Points             float64 `db:"points" json:"points"`
	Wins               int     `db:"wins" json:"wins"`
	WorldChampionships int     `db:"world_championships" json:"world_championships"`
}
