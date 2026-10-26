package store

import (
	"lets-go/internal/models"
	"strings"
)

var drivers = []models.DriverStanding{
	{Position: 1, DriverCode: "VER", Driver: "Max Verstappen", DriverNumber: 3, Points: 454, Team: "Red Bull Racing", Wins: 14},
	{Position: 2, DriverCode: "LEC", Driver: "Charles Leclerc", DriverNumber: 16, Points: 308, Team: "Ferrari", Wins: 3},
	{Position: 3, DriverCode: "RUS", Driver: "George Russell", DriverNumber: 63, Points: 227, Team: "Mercedes", Wins: 0},
}

var constructors = []models.ConstructorStanding{
	{Position: 1, Team: "Red Bull Racing", Points: 759, Wins: 16},
	{Position: 2, Team: "Ferrari", Points: 554, Wins: 4},
	{Position: 3, Team: "Mercedes", Points: 515, Wins: 1},
}

func SearchDrivers(query string) []models.DriverStanding {
	if query == "" {
		return drivers
	}

	query = strings.ToLower(query)
	var results []models.DriverStanding

	for _, driver := range drivers {
		if strings.Contains(strings.ToLower(driver.Driver), query) {
			results = append(results, driver)
		}
	}
	return results
}

func SearchConstructors(query string) []models.ConstructorStanding {
	if query == "" {
		return constructors
	}

	query = strings.ToLower(query)
	var results []models.ConstructorStanding

	for _, constructor := range constructors {
		if strings.Contains(strings.ToLower(constructor.Team), query) {
			results = append(results, constructor)
		}
	}
	return results
}
