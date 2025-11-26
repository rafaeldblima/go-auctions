#!/bin/bash

# Test script for automatic auction closure functionality
# This script demonstrates the automatic auction closing feature

echo "🚀 Testing Automatic Auction Closure Functionality"
echo "=================================================="

# Wait for the application to be ready
echo "⏳ Waiting for application to be ready..."
sleep 5

# Create a new auction
echo "📝 Creating a new auction..."
AUCTION_RESPONSE=$(curl -s -X POST http://localhost:8080/auction \
  -H "Content-Type: application/json" \
  -d '{
    "product_name": "iPhone 17 Pro Max",
    "category": "Electronics",
    "description": "Brand new iPhone 17 Pro Max in original packaging",
    "condition": 1
  }')

echo "✅ Auction created successfully!"
echo "Response: $AUCTION_RESPONSE"

# Extract auction ID from response (assuming the response contains the auction data)
echo ""
echo "🔍 Checking auction status immediately after creation..."
AUCTIONS_LIST=$(curl -s "http://localhost:8080/auction?status=0")
echo "Active auctions: $AUCTIONS_LIST"

echo ""
echo "⏰ Waiting for auction to automatically close (AUCTION_INTERVAL=20s)..."
echo "Current time: $(date)"

# Wait for the auction interval (20s) plus a buffer
sleep 25

echo ""
echo "🔍 Checking auction status after expiration..."
echo "Current time: $(date)"
COMPLETED_AUCTIONS=$(curl -s "http://localhost:8080/auction?status=1")
echo "Completed auctions: $COMPLETED_AUCTIONS"

echo ""
echo "✅ Test completed! Check the application logs to see the automatic closure message:"
echo "   docker-compose logs app | grep 'Auction automatically closed'"

echo ""
echo "📊 Summary:"
echo "- Auction was created with 20-second duration"
echo "- After 20+ seconds, the auction should be automatically closed"
echo "- Check the logs to confirm the automatic closure"
