package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/semmidev/bidder/config"
	"github.com/semmidev/bidder/db"
	"github.com/semmidev/bidder/routes"
)

func main() {
	// Load Config
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Could not load config: %v", err)
	}

	// Connect to Database
	db.ConnectDB(cfg.MongoURI)
	// Setup collections, indexes, and validation
	db.SetupCollections()

	// Setup Fiber App
	app := fiber.New()

	// Setup Routes
	routes.SetupAPIRoutes(app)

	log.Printf("Server starting on port %s", cfg.Port)
	log.Fatal(app.Listen(":" + cfg.Port))
}
