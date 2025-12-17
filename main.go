package main

import (
	"twgo/database"
	"twgo/storage"
	"twgo/ui"
)

func main() {
	// Initialize database
	db := database.NewDatabase(storage.NewLocalStorage("data"))
	EnsureDatabase(db)

	// Create and run the app
	app := ui.NewApp(db)
	if err := app.Run(); err != nil {
		panic(err)
	}
}
