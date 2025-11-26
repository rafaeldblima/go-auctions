package auction

import (
	"context"
	"fullcycle-auction_go/internal/entity/auction_entity"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func TestAuctionAutomaticClosure(t *testing.T) {
	// Set a short auction interval for testing
	os.Setenv("AUCTION_INTERVAL", "2s")
	defer os.Unsetenv("AUCTION_INTERVAL")

	// Setup test MongoDB connection
	ctx := context.Background()
	client, err := mongo.Connect(ctx, options.Client().ApplyURI("mongodb://localhost:27017"))
	if err != nil {
		t.Skip("MongoDB not available for testing")
		return
	}
	defer client.Disconnect(ctx)

	// Create test database
	database := client.Database("test_auctions")
	defer database.Drop(ctx)

	// Create auction repository
	auctionRepo := NewAuctionRepository(database)

	// Create a test auction
	auction, err := auction_entity.CreateAuction(
		"Test Product",
		"Electronics",
		"A test product for auction",
		auction_entity.New,
	)
	assert.NoError(t, err)
	assert.NotNil(t, auction)

	// Create the auction in the database
	createErr := auctionRepo.CreateAuction(ctx, auction)
	assert.NoError(t, createErr)

	// Verify auction is initially active
	foundAuction, findErr := auctionRepo.FindAuctionById(ctx, auction.Id)
	assert.NoError(t, findErr)
	assert.Equal(t, auction_entity.Active, foundAuction.Status)

	// Wait for auction to automatically close (2s + buffer)
	time.Sleep(3 * time.Second)

	// Verify auction is now completed
	foundAuction, findErr = auctionRepo.FindAuctionById(ctx, auction.Id)
	assert.NoError(t, findErr)
	assert.Equal(t, auction_entity.Completed, foundAuction.Status)

	// Verify auction is removed from active auctions map
	auctionRepo.auctionMutex.RLock()
	_, exists := auctionRepo.activeAuctions[auction.Id]
	auctionRepo.auctionMutex.RUnlock()
	assert.False(t, exists, "Auction should be removed from active auctions map")
}

func TestGetAuctionInterval(t *testing.T) {
	// Test with valid duration
	os.Setenv("AUCTION_INTERVAL", "10m")
	interval := getAuctionInterval()
	assert.Equal(t, 10*time.Minute, interval)

	// Test with invalid duration (should return default)
	os.Setenv("AUCTION_INTERVAL", "invalid")
	interval = getAuctionInterval()
	assert.Equal(t, 5*time.Minute, interval)

	// Test with empty environment variable (should return default)
	os.Unsetenv("AUCTION_INTERVAL")
	interval = getAuctionInterval()
	assert.Equal(t, 5*time.Minute, interval)
}

func TestUpdateAuction(t *testing.T) {
	// Setup test MongoDB connection
	ctx := context.Background()
	client, err := mongo.Connect(ctx, options.Client().ApplyURI("mongodb://localhost:27017"))
	if err != nil {
		t.Skip("MongoDB not available for testing")
		return
	}
	defer client.Disconnect(ctx)

	// Create test database
	database := client.Database("test_auctions")
	defer database.Drop(ctx)

	// Create auction repository
	auctionRepo := NewAuctionRepository(database)

	// Create a test auction
	auction, err := auction_entity.CreateAuction(
		"Test Product",
		"Electronics",
		"A test product for auction",
		auction_entity.New,
	)
	assert.NoError(t, err)

	// Create the auction in the database
	createErr := auctionRepo.CreateAuction(ctx, auction)
	assert.NoError(t, createErr)

	// Update auction status
	updateErr := auctionRepo.UpdateAuction(ctx, auction.Id, auction_entity.Completed)
	assert.NoError(t, updateErr)

	// Verify auction status was updated
	foundAuction, findErr := auctionRepo.FindAuctionById(ctx, auction.Id)
	assert.NoError(t, findErr)
	assert.Equal(t, auction_entity.Completed, foundAuction.Status)
}

func TestConcurrentAuctionOperations(t *testing.T) {
	// Set a short auction interval for testing
	os.Setenv("AUCTION_INTERVAL", "1s")
	defer os.Unsetenv("AUCTION_INTERVAL")

	// Setup test MongoDB connection
	ctx := context.Background()
	client, err := mongo.Connect(ctx, options.Client().ApplyURI("mongodb://localhost:27017"))
	if err != nil {
		t.Skip("MongoDB not available for testing")
		return
	}
	defer client.Disconnect(ctx)

	// Create test database
	database := client.Database("test_auctions")
	defer database.Drop(ctx)

	// Create auction repository
	auctionRepo := NewAuctionRepository(database)

	// Create multiple auctions concurrently
	numAuctions := 10
	auctions := make([]*auction_entity.Auction, numAuctions)
	
	for i := 0; i < numAuctions; i++ {
		auction, err := auction_entity.CreateAuction(
			"Test Product",
			"Electronics",
			"A test product for auction",
			auction_entity.New,
		)
		assert.NoError(t, err)
		auctions[i] = auction

		// Create auction in goroutine to test concurrency
		go func(a *auction_entity.Auction) {
			createErr := auctionRepo.CreateAuction(ctx, a)
			assert.NoError(t, createErr)
		}(auction)
	}

	// Wait for all auctions to be created and then closed
	time.Sleep(2 * time.Second)

	// Verify all auctions are completed
	for _, auction := range auctions {
		foundAuction, findErr := auctionRepo.FindAuctionById(ctx, auction.Id)
		assert.NoError(t, findErr)
		assert.Equal(t, auction_entity.Completed, foundAuction.Status)
	}

	// Verify no auctions remain in active map
	auctionRepo.auctionMutex.RLock()
	activeCount := len(auctionRepo.activeAuctions)
	auctionRepo.auctionMutex.RUnlock()
	assert.Equal(t, 0, activeCount, "No auctions should remain in active map")
}
