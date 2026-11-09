package store

import (
	"database/sql"
	"fmt"

	"github.com/chlxyz/trying-go/internal/models"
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

func GetDriverDetail(db *sql.DB, driver_name string) ([]models.DriverDetail, error) {
	query := `
		SELECT
			CONCAT(b.first_name, ' ', b.last_name) AS name,
			b.nationality,
			COALESCE(c.name, 'No Team') AS team_name,
			a.points,
			a.wins,
			b.world_championships
		FROM driver_standings AS a
		LEFT JOIN drivers AS b ON a.driver_id = b.id
		LEFT JOIN teams AS c ON b.team_id = c.id
		WHERE a.after_race_id = (SELECT MAX(after_race_id) FROM driver_standings)
	`
	var args []any

	if driver_name != "" {
		query += ` AND CONCAT(b.first_name, ' ', b.last_name) = ?`
		args = append(args, driver_name)
	}

	query += ` ORDER BY a.position ASC`

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("query driver detail: %w", err)
	}
	defer rows.Close()

	details := []models.DriverDetail{}
	for rows.Next() {
		var d models.DriverDetail
		if err := rows.Scan(
			&d.Name,               // 1. CONCAT(b.first_name, ' ', b.last_name)
			&d.Nationality,        // 2. b.nationality
			&d.TeamName,           // 3. COALESCE(c.name, 'No Team')
			&d.Points,             // 4. a.points (2026 season points)
			&d.Wins,               // 5. a.wins (2026 season wins)
			&d.WorldChampionships, // 6. b.world_championships
		); err != nil {
			return nil, fmt.Errorf("scan driver detail: %w", err)
		}
		details = append(details, d)
	}
	return details, rows.Err()
}

func GetConstructorDetail(db *sql.DB, constructor_name string) ([]models.ConstructorDetail, error) {
	query := `
		SELECT
			c.name,
			c.power_unit_supplier,
			cs.points,
			cs.wins,
			c.world_championships
		FROM constructor_standings AS cs
		LEFT JOIN teams AS c ON cs.team_id = c.id
		WHERE cs.after_race_id = (SELECT MAX(after_race_id) FROM constructor_standings)
	`
	var args []any

	if constructor_name != "" {
		query += ` AND c.name = ?`
		args = append(args, constructor_name)
	}

	query += ` ORDER BY cs.position ASC`

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("query constructor detail: %w", err)
	}
	defer rows.Close()

	details := []models.ConstructorDetail{}
	for rows.Next() {
		var d models.ConstructorDetail
		if err := rows.Scan(
			&d.Name,               // 1. c.name
			&d.PowerUnitSupplier,  // 2. c.power_unit_supplier
			&d.Points,             // 3. cs.points
			&d.Wins,               // 4. cs.wins
			&d.WorldChampionships, // 5. c.world_championships
		); err != nil {
			return nil, fmt.Errorf("scan constructor detail: %w", err)
		}
		details = append(details, d)
	}
	return details, rows.Err()
}
