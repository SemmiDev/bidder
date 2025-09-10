package repositories

import (
	"context"

	"github.com/semmidev/bidder/db"
	"github.com/semmidev/bidder/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func CreateItem(item *models.Item) (*mongo.InsertOneResult, error) {
	return db.ItemCollection.InsertOne(context.Background(), item)
}

func GetItemByID(id primitive.ObjectID) (*models.Item, error) {
	var item models.Item
	err := db.ItemCollection.FindOne(context.Background(), bson.M{"_id": id}).Decode(&item)
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func GetAllItems(filter bson.M) ([]models.Item, error) {
	var items []models.Item
	opts := options.Find().SetSort(bson.D{{Key: "endTime", Value: 1}}) // Sort by soonest to end
	cursor, err := db.ItemCollection.Find(context.Background(), filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	if err = cursor.All(context.Background(), &items); err != nil {
		return nil, err
	}
	return items, nil
}
