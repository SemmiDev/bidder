package repositories

import (
	"context"

	"github.com/gofiber/fiber/v2/log"
	"github.com/semmidev/bidder/db"
	"github.com/semmidev/bidder/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func CreateUser(user *models.User) (*mongo.InsertOneResult, error) {
	return db.UserCollection.InsertOne(context.Background(), user)
}

func GetUserByEmail(email string) (*models.User, error) {
	var user models.User
	err := db.UserCollection.FindOne(context.Background(), bson.M{"email": email}).Decode(&user)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func GetUserByID(id primitive.ObjectID) (*models.User, error) {
	var user models.User
	err := db.UserCollection.FindOne(context.Background(), bson.M{"_id": id}).Decode(&user)
	if err != nil {
		log.Errorf("GetUserByID error: %v", err)
		return nil, err
	}
	return &user, nil
}
