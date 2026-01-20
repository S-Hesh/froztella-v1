package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
    
    // Import our new packages
    "froztella/internal/database"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	// 1. Initialize Database
	db, err := database.NewDatabase()
	if err != nil {
		log.Fatal("Failed to initialize database:", err)
	}
	defer db.Close() // Close connection when app exits

	// 2. Run Migrations
	if err := db.InitSchema(); err != nil {
		log.Fatal("Failed to run schema migrations:", err)
	}
    
    log.Println("Database initialized successfully.")

	// Create an instance of the app structure
    // Pass the DB to the App so it can use it
	app := NewApp(db)

	// Create application with Wails
	err = wails.Run(&options.App{
		Title:  "Froztella POS",
		Width:  1024,
		Height: 768,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1},
		OnStartup:        app.startup,
		Bind: []interface{}{
			app,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}