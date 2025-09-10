package repositories

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/semmidev/bidder/db"
	"github.com/semmidev/bidder/models"
	"github.com/shopspring/decimal" // Pastikan import ini ada
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// PlaceBidTransaction handles the entire bidding process in a single atomic transaction.
// It now accepts decimal.Decimal for precision.
func PlaceBidTransaction(itemID, userID primitive.ObjectID, bidAmount decimal.Decimal) error {
	session, err := db.MongoClient.StartSession()
	if err != nil {
		return err
	}
	defer session.EndSession(context.Background())

	slog.Info("--------------------")
	slog.Info("place bid transaction data", "itemID", itemID, "userID", userID, "amount", bidAmount)
	slog.Info("--------------------")

	// The core transaction logic, now more robust.
	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {
		// 1. Find the item to bid on.
		var item models.Item
		if err := db.ItemCollection.FindOne(sessCtx, bson.M{"_id": itemID}).Decode(&item); err != nil {
			slog.Warn("item not found", "err", err)
			return nil, errors.New("item not found")
		}

		// 2. Validate the bid logic.
		if item.Status != models.StatusActive {
			return nil, errors.New("auction is not active")
		}
		if time.Now().After(item.EndTime) {
			return nil, errors.New("auction has ended")
		}
		if item.SellerID == userID {
			return nil, errors.New("seller cannot bid on their own item")
		}
		// Gunakan metode dari pustaka decimal untuk perbandingan yang aman.
		if bidAmount.LessThanOrEqual(item.CurrentPrice) {
			return nil, errors.New("bid amount must be higher than the current price")
		}

		// 3. (LOGIKA BARU) Jika ada penawar tertinggi sebelumnya, kembalikan saldonya.
		if !item.HighestBidderID.IsZero() {
			// Temukan penawar sebelumnya.
			var previousBidder models.User
			err := db.UserCollection.FindOne(sessCtx, bson.M{"_id": item.HighestBidderID}).Decode(&previousBidder)
			if err != nil {
				return nil, errors.New("could not find previous bidder to refund")
			}

			// Kembalikan saldo sebesar harga saat ini (tawaran tertinggi sebelumnya).
			refundedBalance := previousBidder.Balance.Add(item.CurrentPrice)
			_, err = db.UserCollection.UpdateOne(sessCtx,
				bson.M{"_id": item.HighestBidderID},
				bson.M{"$set": bson.M{"balance": refundedBalance}},
			)
			if err != nil {
				return nil, errors.New("failed to refund previous bidder")
			}
		}

		// 4. (LOGIKA BARU) Kurangi saldo penawar saat ini.
		var currentUser models.User
		if err := db.UserCollection.FindOne(sessCtx, bson.M{"_id": userID}).Decode(&currentUser); err != nil {
			return nil, errors.New("current bidder not found")
		}
		if currentUser.Balance.LessThan(bidAmount) {
			return nil, errors.New("insufficient balance to place this bid")
		}
		newBalance := currentUser.Balance.Sub(bidAmount)
		_, err = db.UserCollection.UpdateOne(sessCtx,
			bson.M{"_id": userID},
			bson.M{"$set": bson.M{"balance": newBalance}},
		)
		if err != nil {
			return nil, errors.New("failed to update bidder's balance")
		}

		// 5. Buat dokumen bid baru.
		newBid := models.Bid{
			ID:        primitive.NewObjectID(),
			ItemID:    itemID,
			UserID:    userID,
			Amount:    bidAmount, // Simpan sebagai decimal
			CreatedAt: time.Now(),
		}
		if _, err := db.BidCollection.InsertOne(sessCtx, newBid); err != nil {
			return nil, errors.New("failed to record new bid")
		}

		// 6. Perbarui item dengan harga dan penawar tertinggi yang baru.
		update := bson.M{
			"$set": bson.M{
				"currentPrice":    bidAmount, // Simpan sebagai decimal
				"highestBidderID": userID,
				"updatedAt":       time.Now(),
			},
		}
		if _, err := db.ItemCollection.UpdateOne(sessCtx, bson.M{"_id": itemID}, update); err != nil {
			return nil, errors.New("failed to update item price")
		}

		// Jika semua operasi di atas berhasil, transaksi akan di-commit.
		return nil, nil
	}

	// Mulai transaksi.
	_, err = session.WithTransaction(context.Background(), callback)
	return err
}

// GetItemBidHistory menggunakan aggregation untuk mengambil riwayat tawaran.
// Logika pipeline tidak berubah, karena driver akan menangani decoding ke struct yang benar.
func GetItemBidHistory(itemID primitive.ObjectID) ([]models.BidHistory, error) {
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{"itemID": itemID}}},
		{{Key: "$sort", Value: bson.D{{Key: "createdAt", Value: -1}}}}, // pakai bson.D
		{{Key: "$lookup", Value: bson.M{
			"from":         "users",
			"localField":   "userID",
			"foreignField": "_id",
			"as":           "bidderInfo",
		}}},
		{{Key: "$unwind", Value: "$bidderInfo"}},
		{{Key: "$project", Value: bson.M{
			"_id":       0,
			"amount":    "$amount",
			"createdAt": "$createdAt",
			"bidder":    "$bidderInfo.username",
		}}},
	}

	cursor, err := db.BidCollection.Aggregate(context.Background(), pipeline)
	if err != nil {
		slog.Warn("failed to aggregate item bids", "err", err)
		return nil, err
	}
	defer cursor.Close(context.Background())

	var results []models.BidHistory
	if err = cursor.All(context.Background(), &results); err != nil {
		slog.Warn("failed to decode item bids", "err", err)
		return nil, err
	}
	return results, nil
}
