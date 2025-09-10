package models

import (
	"encoding/json"
	"time"

	"github.com/shopspring/decimal"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Bid struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	ItemID    primitive.ObjectID `bson:"itemID" json:"itemID"`
	UserID    primitive.ObjectID `bson:"userID" json:"userID"`
	Amount    decimal.Decimal    `bson:"amount" json:"amount"`
	CreatedAt time.Time          `bson:"createdAt" json:"createdAt"`
}

type BidHistory struct {
	Amount    primitive.Decimal128 `bson:"amount" json:"amount"`
	CreatedAt time.Time            `bson:"createdAt" json:"createdAt"`
	Bidder    string               `bson:"bidder" json:"bidder"`
}

func (b BidHistory) MarshalJSON() ([]byte, error) {
	amountStr := b.Amount.String()
	return json.Marshal(struct {
		Amount    string    `json:"amount"`
		CreatedAt time.Time `json:"createdAt"`
		Bidder    string    `json:"bidder"`
	}{
		Amount:    amountStr,
		CreatedAt: b.CreatedAt,
		Bidder:    b.Bidder,
	})
}
