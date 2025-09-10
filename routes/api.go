package routes

import (
	"github.com/gofiber/fiber/v2"
	"github.com/semmidev/bidder/handlers"
	"github.com/semmidev/bidder/middleware"
)

func SetupAPIRoutes(app *fiber.App) {
	api := app.Group("/api")

	// Auth routes
	auth := api.Group("/auth")
	auth.Post("/register", handlers.Register)
	auth.Post("/login", handlers.Login)

	// Item routes
	items := api.Group("/items")
	items.Get("/", handlers.GetAllItems)           // Implement this handler for listing items
	items.Get("/:id", handlers.GetItemByID)        // Implement this handler for item detail
	items.Get("/:id/bids", handlers.GetBidHistory) // Get aggregated bid history

	// Authenticated routes
	items.Post("/", middleware.AuthRequired, handlers.CreateItem) // Implement this handler
	items.Post("/:id/bid", middleware.AuthRequired, handlers.PlaceBid)
}
