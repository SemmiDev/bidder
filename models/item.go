package models

import (
	"time"

	"github.com/shopspring/decimal"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ItemStatus string

const (
	StatusPending  ItemStatus = "pending"
	StatusActive   ItemStatus = "active"
	StatusFinished ItemStatus = "finished"
	StatusCanceled ItemStatus = "canceled"
)

type Item struct {
	ID              primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Name            string             `bson:"name" json:"name"`
	Description     string             `bson:"description" json:"description"`
	StartPrice      decimal.Decimal    `bson:"startPrice" json:"startPrice"`
	CurrentPrice    decimal.Decimal    `bson:"currentPrice" json:"currentPrice"`
	SellerID        primitive.ObjectID `bson:"sellerID" json:"sellerID"`
	HighestBidderID primitive.ObjectID `bson:"highestBidderID,omitempty" json:"highestBidderID,omitempty"`
	StartTime       time.Time          `bson:"startTime" json:"startTime"`
	EndTime         time.Time          `bson:"endTime" json:"endTime"`
	Status          ItemStatus         `bson:"status" json:"status"`
	CreatedAt       time.Time          `bson:"createdAt" json:"createdAt"`
	UpdatedAt       time.Time          `bson:"updatedAt" json:"updatedAt"`
}
