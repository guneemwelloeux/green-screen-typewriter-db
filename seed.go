package main

import (
	"fmt"
	"twgo/database"
	"twgo/models"
)

// EnsureDatabase seeds the database with initial data if empty
func EnsureDatabase(db *database.Database) {
	// Check if database already has records
	records, err := db.List()
	if err != nil {
		panic(err)
	}

	// Only initialize if database is empty
	if len(records) > 0 {
		return
	}

	// Define initial data rows
	data := [][]string{
		{"TW-001", "Royal", "Quiet De Luxe", "1953", "Excellent", "KMM5487562"},
		{"TW-002", "Underwood", "Champion", "1939", "Good", "5783421-5"},
		{"TW-003", "Smith Corona", "Silent Super", "1941", "Fair", "5S284759"},
		{"TW-004", "Olivetti", "Lettera 32", "1963", "Excellent", "3829457"},
		{"TW-005", "Remington", "Noiseless", "1935", "Good", "NS477823"},
		{"TW-006", "Hermes", "3000", "1958", "Excellent", "3284756"},
		{"TW-007", "IBM", "Selectric", "1971", "Fair", "IBM-5823"},
		{"TW-008", "Olympia", "SM3", "1954", "Excellent", "1893467"},
		{"TW-009", "Adler", "Tippa", "1965", "Good", "6483920"},
		{"TW-010", "Corona", "Standard", "1927", "Poor", "COR-9283"},
		{"TW-011", "Torpedo", "18", "1961", "Good", "TP-847562"},
		{"TW-012", "Facit", "TP1", "1965", "Excellent", "FC-192847"},
		{"TW-013", "Brother", "Deluxe 1522", "1975", "Fair", "BR-552341"},
		{"TW-014", "Royal", "Aristocrat", "1947", "Good", "KMG-88934"},
		{"TW-015", "Underwood", "Universal", "1935", "Poor", "UC-776234"},
		{"TW-016", "Remington", "Portable 5", "1937", "Excellent", "RP5-44221"},
		{"TW-017", "Olivetti", "Valentine", "1969", "Excellent", "VAL-29384"},
		{"TW-018", "Hermes", "Baby", "1956", "Good", "HB-847562"},
		{"TW-019", "Olympia", "Splendid 66", "1959", "Excellent", "SP66-9283"},
		{"TW-020", "Smith Corona", "Sterling", "1946", "Fair", "SCS-77234"},
	}

	for _, record := range data {
		tw := &models.Typewriter{
			ID:           record[0],
			Manufacturer: record[1],
			Model:        record[2],
			Year:         0,
			Condition:    record[4],
			Serial:       record[5],
		}
		if _, err := fmt.Sscanf(record[3], "%d", &tw.Year); err != nil {
			panic(err)
		}
		if err := db.Create(tw); err != nil {
			panic(err)
		}
	}
}
