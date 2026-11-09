package store

import (
	"database/sql"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	f1 "github.com/kostplu/jolpica-go"
)

// jolpicaBaseURL has no trailing slash: the library prefixes paths with "/",
// and "f1//2026/..." returns 404.
const jolpicaBaseURL = "https://api.jolpi.ca/ergast/f1"

func newF1Client() *f1.Client {
	return f1.NewClientWithBaseURL(jolpicaBaseURL)
}

// teamSlugs maps Jolpica constructor IDs to the slugs already used in the teams table.
var teamSlugs = map[string]string{
	"mercedes":     "mercedes",
	"ferrari":      "ferrari",
	"red_bull":     "red-bull",
	"mclaren":      "mclaren",
	"rb":           "racing-bulls",
	"alpine":       "alpine",
	"haas":         "haas",
	"audi":         "audi",
	"williams":     "williams",
	"aston_martin": "aston-martin",
	"cadillac":     "cadillac",
}

// powerUnits is our own mapping; the Jolpica API has no power unit field.
// shortcut: 2026 grid, add a per-season table when the grid/suppliers change.
var powerUnits = map[string]string{
	"mercedes":     "Mercedes",
	"ferrari":      "Ferrari",
	"red_bull":     "Red Bull Ford",
	"mclaren":      "Mercedes",
	"rb":           "Red Bull Ford",
	"alpine":       "Mercedes",
	"haas":         "Ferrari",
	"audi":         "Audi",
	"williams":     "Mercedes",
	"aston_martin": "Honda",
	"cadillac":     "Ferrari",
}

// SyncSeason stores the standings after the latest completed round of season.
// It is a no-op when that round is already in the database.
// shortcut: only the latest round is stored; rounds missed while the server is
// offline are skipped, which is fine for the MAX(after_race_id) dashboard query.
func SyncSeason(db *sql.DB, season int) error {
	client := newF1Client()

	driverLists, err := client.GetAllDriverStandings(f1.WithSeason(season))
	if err != nil {
		return fmt.Errorf("fetch driver standings: %w", err)
	}
	constructorLists, err := client.GetAllConstructorStandings(f1.WithSeason(season))
	if err != nil {
		return fmt.Errorf("fetch constructor standings: %w", err)
	}
	if len(driverLists) == 0 || len(constructorLists) == 0 {
		return fmt.Errorf("no standings returned for season %d", season)
	}

	round := int(driverLists[0].Round)
	var afterRaceID uint
	if err := db.QueryRow(`SELECT id FROM races WHERE season_year = ? AND round_number = ?`, season, round).Scan(&afterRaceID); err != nil {
		return fmt.Errorf("find race %d round %d: %w", season, round, err)
	}

	var already int
	if err := db.QueryRow(`SELECT COUNT(*) FROM driver_standings WHERE after_race_id = ?`, afterRaceID).Scan(&already); err != nil {
		return fmt.Errorf("check existing standings: %w", err)
	}
	if already > 0 {
		return nil
	}

	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin standings sync: %w", err)
	}
	defer tx.Rollback()

	teamIDs := make(map[string]uint)
	for _, cs := range constructorLists[0].ConstructorStandings {
		teamID, err := upsertTeam(tx, cs)
		if err != nil {
			return err
		}
		teamIDs[cs.Constructor.ConstructorID] = teamID

		if _, err := tx.Exec(`
			INSERT INTO constructor_standings (team_id, after_race_id, position, points, wins)
			VALUES (?, ?, ?, ?, ?)
			ON DUPLICATE KEY UPDATE position = VALUES(position), points = VALUES(points), wins = VALUES(wins)`,
			teamID, afterRaceID, int(cs.Position), float64(cs.Points), int(cs.Wins),
		); err != nil {
			return fmt.Errorf("store constructor standing %s: %w", cs.Constructor.ConstructorID, err)
		}
	}

	for _, ds := range driverLists[0].DriverStandings {
		if ds.Driver.Code == "" {
			log.Printf("sync: skipping %s %s, no driver code", ds.Driver.GivenName, ds.Driver.FamilyName)
			continue
		}

		// A driver can change team mid-season; the last constructor is the current one.
		var teamID *uint
		if n := len(ds.Constructors); n > 0 {
			if id, ok := teamIDs[ds.Constructors[n-1].ConstructorID]; ok {
				teamID = &id
			}
		}

		driverID, err := upsertDriver(tx, ds.Driver, teamID)
		if err != nil {
			return err
		}

		if _, err := tx.Exec(`
			INSERT INTO driver_standings (driver_id, after_race_id, position, points, wins)
			VALUES (?, ?, ?, ?, ?)
			ON DUPLICATE KEY UPDATE position = VALUES(position), points = VALUES(points), wins = VALUES(wins)`,
			driverID, afterRaceID, int(ds.Position), float64(ds.Points), int(ds.Wins),
		); err != nil {
			return fmt.Errorf("store driver standing %s: %w", ds.Driver.Code, err)
		}
	}

	if _, err := tx.Exec(`
		UPDATE races SET status = 'completed'
		WHERE season_year = ? AND round_number <= ? AND status = 'scheduled'`,
		season, round,
	); err != nil {
		return fmt.Errorf("mark races completed: %w", err)
	}

	return tx.Commit()
}

// SyncTitles counts championships from final standings, since the API has no
// title field. A full recount is ~150 requests, so the completed season is
// recorded in sync_meta and the recount runs at most once per year.
func SyncTitles(db *sql.DB) error {
	year := time.Now().Year()

	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS sync_meta (k VARCHAR(64) PRIMARY KEY, v VARCHAR(255) NOT NULL)`); err != nil {
		return fmt.Errorf("create sync_meta: %w", err)
	}
	var marker string
	err := db.QueryRow(`SELECT v FROM sync_meta WHERE k = 'titles_season'`).Scan(&marker)
	if err != nil && err != sql.ErrNoRows {
		return fmt.Errorf("read titles marker: %w", err)
	}
	through, _ := strconv.Atoi(marker)

	client := newF1Client()

	// Find the last season that can have a champion.
	races, err := client.GetRaces(f1.WithSeason(year), f1.WithLimit(100))
	if err != nil {
		return fmt.Errorf("fetch %d races: %w", year, err)
	}
	target := year - 1
	if races.PageInfo.Total > 0 {
		current, err := client.GetDriverStandings(f1.WithSeason(year), f1.WithLimit(1))
		if err != nil {
			return fmt.Errorf("fetch %d driver standings: %w", year, err)
		}
		if len(current.StandingsLists) > 0 && int(current.StandingsLists[0].Round) >= races.PageInfo.Total {
			target = year
		}
	}
	if through >= target {
		return nil
	}

	log.Printf("titles: recounting championships, this takes a few minutes")

	seasons, err := client.GetAllSeasons()
	if err != nil {
		return fmt.Errorf("fetch seasons: %w", err)
	}

	// Drivers from before Ergast exposed codes have none, so keep a name lookup.
	nameCodes := make(map[string]string)
	rows, err := db.Query(`SELECT driver_code, first_name, last_name FROM drivers`)
	if err != nil {
		return fmt.Errorf("load driver names: %w", err)
	}
	for rows.Next() {
		var code, first, last string
		if err := rows.Scan(&code, &first, &last); err != nil {
			rows.Close()
			return fmt.Errorf("scan driver name: %w", err)
		}
		nameCodes[strings.ToLower(first+" "+last)] = code
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return fmt.Errorf("load driver names: %w", err)
	}

	driverTitles := make(map[string]int)
	teamTitles := make(map[string]int)

	for _, s := range seasons {
		season := int(s.Season)

		dl, err := client.GetDriverStandings(f1.WithSeason(season), f1.WithLimit(1))
		if err != nil {
			return fmt.Errorf("fetch %d driver standings: %w", season, err)
		}
		cl, err := client.GetConstructorStandings(f1.WithSeason(season), f1.WithLimit(1))
		if err != nil {
			return fmt.Errorf("fetch %d constructor standings: %w", season, err)
		}

		// Only past seasons are guaranteed to be complete. The current one counts
		// once its last scheduled round has been run.
		finished := season < year
		if !finished {
			races, err := client.GetRaces(f1.WithSeason(season), f1.WithLimit(100))
			if err != nil {
				return fmt.Errorf("fetch %d races: %w", season, err)
			}
			finished = len(dl.StandingsLists) > 0 &&
				int(dl.StandingsLists[0].Round) >= races.PageInfo.Total && races.PageInfo.Total > 0
		}

		if finished {
			if len(dl.StandingsLists) > 0 && len(dl.StandingsLists[0].DriverStandings) > 0 {
				champ := dl.StandingsLists[0].DriverStandings[0]
				if int(champ.Position) == 1 {
					code := champ.Driver.Code
					if code == "" {
						code = nameCodes[strings.ToLower(champ.Driver.GivenName+" "+champ.Driver.FamilyName)]
					}
					if code != "" {
						driverTitles[code]++
					}
				}
			}
			if len(cl.StandingsLists) > 0 && len(cl.StandingsLists[0].ConstructorStandings) > 0 {
				champ := cl.StandingsLists[0].ConstructorStandings[0]
				if int(champ.Position) == 1 {
					if slug, ok := teamSlugs[champ.Constructor.ConstructorID]; ok {
						teamTitles[slug]++
					}
				}
			}
		}

		// Two requests per season, paced for the 20 requests/minute limit.
		time.Sleep(6500 * time.Millisecond)
	}

	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin titles sync: %w", err)
	}
	defer tx.Rollback()

	for code, n := range driverTitles {
		if _, err := tx.Exec(`UPDATE drivers SET world_championships = ? WHERE driver_code = ?`, n, code); err != nil {
			return fmt.Errorf("update titles for %s: %w", code, err)
		}
	}
	for slug, n := range teamTitles {
		if _, err := tx.Exec(`UPDATE teams SET world_championships = ? WHERE slug = ?`, n, slug); err != nil {
			return fmt.Errorf("update titles for %s: %w", slug, err)
		}
	}
	if _, err := tx.Exec(`
		INSERT INTO sync_meta (k, v) VALUES ('titles_season', ?)
		ON DUPLICATE KEY UPDATE v = VALUES(v)`, strconv.Itoa(target),
	); err != nil {
		return fmt.Errorf("save titles marker: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return err
	}
	log.Printf("titles: done")
	return nil
}

func upsertTeam(tx *sql.Tx, cs f1.ConstructorStanding) (uint, error) {
	slug, ok := teamSlugs[cs.Constructor.ConstructorID]
	if !ok {
		return 0, fmt.Errorf("unknown constructor %q, add it to teamSlugs", cs.Constructor.ConstructorID)
	}

	var id uint
	err := tx.QueryRow(`SELECT id FROM teams WHERE slug = ?`, slug).Scan(&id)
	if err == nil {
		// Keep the API-independent power unit mapping authoritative.
		if unit := powerUnits[cs.Constructor.ConstructorID]; unit != "" {
			if _, err := tx.Exec(`UPDATE teams SET power_unit_supplier = ? WHERE id = ?`, unit, id); err != nil {
				return 0, fmt.Errorf("update team %s: %w", slug, err)
			}
		}
		return id, nil
	}
	if err != sql.ErrNoRows {
		return 0, fmt.Errorf("lookup team %s: %w", slug, err)
	}

	res, err := tx.Exec(`
		INSERT INTO teams (name, slug, power_unit_supplier, base_country)
		VALUES (?, ?, ?, ?)`,
		cs.Constructor.Name, slug, powerUnits[cs.Constructor.ConstructorID], cs.Constructor.Nationality,
	)
	if err != nil {
		return 0, fmt.Errorf("insert team %s: %w", slug, err)
	}
	newID, err := res.LastInsertId()
	return uint(newID), err
}

func upsertDriver(tx *sql.Tx, d f1.Driver, teamID *uint) (uint, error) {
	var id uint
	err := tx.QueryRow(`SELECT id FROM drivers WHERE driver_code = ?`, d.Code).Scan(&id)
	if err == nil {
		if _, err := tx.Exec(`
			UPDATE drivers SET first_name = ?, last_name = ?, nationality = ?, team_id = ?, is_active = 1
			WHERE id = ?`,
			d.GivenName, d.FamilyName, d.Nationality, teamID, id,
		); err != nil {
			return 0, fmt.Errorf("update driver %s: %w", d.Code, err)
		}
		return id, nil
	}
	if err != sql.ErrNoRows {
		return 0, fmt.Errorf("lookup driver %s: %w", d.Code, err)
	}

	res, err := tx.Exec(`
		INSERT INTO drivers (permanent_number, driver_code, first_name, last_name, nationality, team_id, is_active)
		VALUES (?, ?, ?, ?, ?, ?, 1)`,
		int(d.PermanentNumber), d.Code, d.GivenName, d.FamilyName, d.Nationality, teamID,
	)
	if err != nil {
		return 0, fmt.Errorf("insert driver %s: %w", d.Code, err)
	}
	newID, err := res.LastInsertId()
	return uint(newID), err
}
