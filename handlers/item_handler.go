package handlers

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/semmidev/bidder/models"
	"github.com/semmidev/bidder/repositories"
	"github.com/shopspring/decimal"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type CreateItemRequest struct {
	Name        string    `json:"name"`
	Description string    `json:"description"`
	StartPrice  string    `json:"startPrice"`
	EndTime     time.Time `json:"endTime"`
}

func CreateItem(c *fiber.Ctx) error {
	var req CreateItemRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Cannot parse JSON"})
	}

	startPriceDecimal, err := decimal.NewFromString(req.StartPrice)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid startPrice format"})
	}
	if startPriceDecimal.IsNegative() {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "startPrice cannot be negative"})
	}

	sellerID := c.Locals("userID").(primitive.ObjectID)

	newItem := models.Item{
		Name:         req.Name,
		Description:  req.Description,
		StartPrice:   startPriceDecimal,
		CurrentPrice: startPriceDecimal, // Initially current price is the start price
		SellerID:     sellerID,
		StartTime:    time.Now(),
		EndTime:      req.EndTime,
		Status:       models.StatusActive, // Automatically active on creation
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	result, err := repositories.CreateItem(&newItem)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create item"})
	}

	return c.Status(fiber.StatusCreated).JSON(result)
}

func GetAllItems(c *fiber.Ctx) error {
	// Filter to get only active items that have not ended
	filter := bson.M{
		"status":  models.StatusActive,
		"endTime": bson.M{"$gt": time.Now()},
	}
	items, err := repositories.GetAllItems(filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch items"})
	}
	return c.JSON(items)
}

func GetItemByID(c *fiber.Ctx) error {
	id, err := primitive.ObjectIDFromHex(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid item ID"})
	}

	item, err := repositories.GetItemByID(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Item not found"})
	}
	return c.JSON(item)
}
