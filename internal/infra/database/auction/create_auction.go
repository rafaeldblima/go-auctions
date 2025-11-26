package auction

import (
	"context"
	"fmt"
	"fullcycle-auction_go/configuration/logger"
	"fullcycle-auction_go/internal/entity/auction_entity"
	"fullcycle-auction_go/internal/internal_error"
	"os"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type AuctionEntityMongo struct {
	Id          string                          `bson:"_id"`
	ProductName string                          `bson:"product_name"`
	Category    string                          `bson:"category"`
	Description string                          `bson:"description"`
	Condition   auction_entity.ProductCondition `bson:"condition"`
	Status      auction_entity.AuctionStatus    `bson:"status"`
	Timestamp   int64                           `bson:"timestamp"`
}
type AuctionRepository struct {
	Collection        *mongo.Collection
	auctionInterval   time.Duration
	activeAuctions    map[string]time.Time
	auctionMutex      *sync.RWMutex
}

func NewAuctionRepository(database *mongo.Database) *AuctionRepository {
	return &AuctionRepository{
		Collection:      database.Collection("auctions"),
		auctionInterval: getAuctionInterval(),
		activeAuctions:  make(map[string]time.Time),
		auctionMutex:    &sync.RWMutex{},
	}
}

func (ar *AuctionRepository) CreateAuction(
	ctx context.Context,
	auctionEntity *auction_entity.Auction) *internal_error.InternalError {
	auctionEntityMongo := &AuctionEntityMongo{
		Id:          auctionEntity.Id,
		ProductName: auctionEntity.ProductName,
		Category:    auctionEntity.Category,
		Description: auctionEntity.Description,
		Condition:   auctionEntity.Condition,
		Status:      auctionEntity.Status,
		Timestamp:   auctionEntity.Timestamp.Unix(),
	}
	_, err := ar.Collection.InsertOne(ctx, auctionEntityMongo)
	if err != nil {
		logger.Error("Error trying to insert auction", err)
		return internal_error.NewInternalServerError("Error trying to insert auction")
	}

	// Calculate auction end time and store it
	auctionEndTime := auctionEntity.Timestamp.Add(ar.auctionInterval)
	ar.auctionMutex.Lock()
	ar.activeAuctions[auctionEntity.Id] = auctionEndTime
	ar.auctionMutex.Unlock()

	// Start goroutine to automatically close auction when time expires
	go ar.scheduleAuctionClosure(auctionEntity.Id, auctionEndTime)

	return nil
}

// UpdateAuction updates the auction status in the database
func (ar *AuctionRepository) UpdateAuction(
	ctx context.Context,
	auctionId string,
	status auction_entity.AuctionStatus) *internal_error.InternalError {
	filter := bson.M{"_id": auctionId}
	update := bson.M{"$set": bson.M{"status": status}}

	_, err := ar.Collection.UpdateOne(ctx, filter, update)
	if err != nil {
		logger.Error("Error trying to update auction status", err)
		return internal_error.NewInternalServerError("Error trying to update auction status")
	}

	return nil
}

// scheduleAuctionClosure schedules the automatic closure of an auction
func (ar *AuctionRepository) scheduleAuctionClosure(auctionId string, endTime time.Time) {
	// Calculate the duration until the auction should close
	duration := time.Until(endTime)
	
	// If the auction has already expired, close it immediately
	if duration <= 0 {
		ar.closeExpiredAuction(auctionId)
		return
	}

	// Wait for the auction to expire
	timer := time.NewTimer(duration)
	defer timer.Stop()

	select {
	case <-timer.C:
		ar.closeExpiredAuction(auctionId)
	}
}

// closeExpiredAuction closes an expired auction and removes it from active auctions
func (ar *AuctionRepository) closeExpiredAuction(auctionId string) {
	ctx := context.Background()
	
	// Check if auction is still active before closing
	ar.auctionMutex.Lock()
	_, exists := ar.activeAuctions[auctionId]
	if !exists {
		ar.auctionMutex.Unlock()
		return // Auction already closed or doesn't exist
	}
	delete(ar.activeAuctions, auctionId)
	ar.auctionMutex.Unlock()

	// Update auction status to Completed
	err := ar.UpdateAuction(ctx, auctionId, auction_entity.Completed)
	if err != nil {
		logger.Error("Error closing expired auction", err)
		return
	}

	logger.Info(fmt.Sprintf("Auction automatically closed: %s", auctionId))
}

// getAuctionInterval retrieves the auction interval from environment variables
func getAuctionInterval() time.Duration {
	auctionInterval := os.Getenv("AUCTION_INTERVAL")
	duration, err := time.ParseDuration(auctionInterval)
	if err != nil {
		return time.Minute * 5 // Default to 5 minutes if not set
	}

	return duration
}
