package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/semmidev/bidder/repositories"
	"github.com/shopspring/decimal" // 1. Impor pustaka decimal
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type BidRequest struct {
	Amount string `json:"amount"`
}

func PlaceBid(c *fiber.Ctx) error {
	// Get item ID from params
	itemID, err := primitive.ObjectIDFromHex(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid item ID"})
	}

	// Get user ID from authenticated context (set by middleware)
	userID, ok := c.Locals("userID").(primitive.ObjectID)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Unauthorized"})
	}

	var req BidRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	// 2. Konversi string ke decimal dan tangani error
	bidAmountDecimal, err := decimal.NewFromString(req.Amount)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid amount format. Must be a valid number string."})
	}

	// 3. Lakukan validasi menggunakan metode dari pustaka decimal
	// Memeriksa apakah jumlah tawaran lebih besar dari nol.
	if !bidAmountDecimal.GreaterThan(decimal.Zero) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Bid amount must be greater than zero"})
	}

	// 4. Panggil fungsi transaksi dengan tipe decimal.Decimal yang benar
	err = repositories.PlaceBidTransaction(itemID, userID, bidAmountDecimal)
	if err != nil {
		// Error dari repository bisa spesifik (misal: "insufficient balance")
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Bid placed successfully"})
}

func GetBidHistory(c *fiber.Ctx) error {
	itemID, err := primitive.ObjectIDFromHex(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid item ID"})
	}

	history, err := repositories.GetItemBidHistory(itemID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Could not fetch bid history"})
	}

	return c.Status(fiber.StatusOK).JSON(history)
}
