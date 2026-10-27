package store

import (
	"database/sql"
	"fmt"
	"lets-go/internal/models"
)

func GetDriverStandings(db *sql.DB, search string) ([]models.DriverStanding, error) {
	query := `
	SELECT ds.position, ds.driver_id, ds.points, ds.wins, d.driver_code, d.permanent_number,
	       CONCAT(d.first_name, ' ', d.last_name), t.name
	FROM driver_standings ds
	JOIN drivers d ON d.id = ds.driver_id
	JOIN teams t ON t.id = d.team_id
	WHERE ds.after_race_id = (SELECT MAX(after_race_id) FROM driver_standings)`
	var args []any

	if search != "" {
		query += ` AND (d.driver_code LIKE ? OR CONCAT(d.first_name, ' ', d.last_name) LIKE ?)`
		like := "%" + search + "%"
		args = append(args, like, like)
	}
	query += ` ORDER BY ds.position`

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("query driver standings: %w", err)
	}
	defer rows.Close()

	standings := []models.DriverStanding{}
	for rows.Next() {
		var s models.DriverStanding
		if err := rows.Scan(&s.Position, &s.DriverID, &s.Points, &s.Wins, &s.DriverCode, &s.DriverNumber, &s.FullName, &s.TeamName); err != nil {
			return nil, fmt.Errorf("scan driver standing: %w", err)
		}
		standings = append(standings, s)
	}
	return standings, rows.Err()
}

func GetConstructorStandings(db *sql.DB, search string) ([]models.ConstructorStanding, error) {
	query := `
	SELECT cs.position, cs.team_id, cs.points, cs.wins, t.name, t.power_unit_supplier
	FROM constructor_standings cs
	JOIN teams t ON t.id = cs.team_id
	WHERE cs.after_race_id = (SELECT MAX(after_race_id) FROM constructor_standings)`
	var args []any

	if search != "" {
		query += ` AND (t.name LIKE ? OR t.slug LIKE ?)`
		like := "%" + search + "%"
		args = append(args, like, like)
	}
	query += ` ORDER BY cs.position`

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("query constructor standings: %w", err)
	}
	defer rows.Close()

	standings := []models.ConstructorStanding{}
	for rows.Next() {
		var s models.ConstructorStanding
		if err := rows.Scan(&s.Position, &s.TeamID, &s.Points, &s.Wins, &s.TeamName, &s.PowerUnitSupplier); err != nil {
			return nil, fmt.Errorf("scan constructor standing: %w", err)
		}
		standings = append(standings, s)
	}
	return standings, rows.Err()
}
