package db

import (
	"context"
	"log"
	"reflect"

	"github.com/shopspring/decimal"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var MongoClient *mongo.Client
var DB *mongo.Database

func ConnectDB(uri string) {
	// 1. Buat instance dari codec kustom kita.
	decimalCodec := &decimalCodec{}

	// 2. Buat registry baru.
	reg := bson.NewRegistry()

	// 3. Daftarkan codec kita untuk TIPE dan PERAN yang spesifik.
	// Daftarkan sebagai ENCODER untuk tipe decimal.Decimal.
	reg.RegisterTypeEncoder(
		reflect.TypeOf(decimal.Decimal{}),
		decimalCodec,
	)
	// Daftarkan sebagai DECODER untuk tipe decimal.Decimal.
	reg.RegisterTypeDecoder(
		reflect.TypeOf(decimal.Decimal{}),
		decimalCodec,
	)

	// 4. Terapkan registry kustom ini ke client options.
	clientOpts := options.Client().ApplyURI(uri).SetRegistry(reg)

	client, err := mongo.Connect(context.TODO(), clientOpts)
	if err != nil {
		log.Fatal(err)
	}

	if err := client.Ping(context.TODO(), nil); err != nil {
		log.Fatal(err)
	}

	MongoClient = client
	DB = client.Database("bidding_db")
	log.Println("Connected to MongoDB with custom Decimal codec!")
}

var (
	UserCollection *mongo.Collection
	ItemCollection *mongo.Collection
	BidCollection  *mongo.Collection
)

// SetupCollections will create collections, indexes, and schema validations
func SetupCollections() {
	// Inisialisasi collection handles
	UserCollection = DB.Collection("users")
	ItemCollection = DB.Collection("items")
	BidCollection = DB.Collection("bids")

	log.Println("Successfully set up collection handles.")

	// User Collection Setup
	userCollection := DB.Collection("users")
	// Create unique index on email and username
	userIndex := []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "email", Value: 1}},
			Options: options.Index().SetUnique(true),
		},
		{
			Keys:    bson.D{{Key: "username", Value: 1}},
			Options: options.Index().SetUnique(true),
		},
	}
	_, err := userCollection.Indexes().CreateMany(context.TODO(), userIndex)
	if err != nil {
		log.Printf("Could not create user indexes: %v", err)
	}

	// Item Collection Setup
	itemCollection := DB.Collection("items")
	// Index on status and endTime for efficient querying of active auctions
	itemIndex := []mongo.IndexModel{
		{
			Keys: bson.D{
				{Key: "status", Value: 1},
				{Key: "endTime", Value: 1},
			},
		},
	}
	_, err = itemCollection.Indexes().CreateMany(context.TODO(), itemIndex)
	if err != nil {
		log.Printf("Could not create item indexes: %v", err)
	}

	// Bid Collection Setup
	bidCollection := DB.Collection("bids")
	// Index on itemID and createdAt for fetching bid history
	bidIndex := []mongo.IndexModel{
		{
			Keys: bson.D{
				{Key: "itemID", Value: 1},
				{Key: "createdAt", Value: -1}, // -1 for descending sort
			},
		},
	}
	_, err = bidCollection.Indexes().CreateMany(context.TODO(), bidIndex)
	if err != nil {
		log.Printf("Could not create bid indexes: %v", err)
	}

	log.Println("Collections and indexes setup complete.")
}
