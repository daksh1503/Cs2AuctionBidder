package redis

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/auctionproject/backend/internal/database"
)

func SetAuctionCache(auctionID uint, data interface{}, ttl time.Duration) error {
	key := getAuctionKey(auctionID)
	jsonData, err := json.Marshal(data)
	if err != nil {
		return err
	}
	return database.RedisClient.Set(database.RedisCtx, key, jsonData, ttl).Err()
}

func GetAuctionCache(auctionID uint, dest interface{}) error {
	key := getAuctionKey(auctionID)
	data, err := database.RedisClient.Get(database.RedisCtx, key).Result()
	if err != nil {
		return err
	}
	return json.Unmarshal([]byte(data), dest)
}

func SetHighestBid(auctionID uint, bidData interface{}, ttl time.Duration) error {
	key := getHighestBidKey(auctionID)
	jsonData, err := json.Marshal(bidData)
	if err != nil {
		return err
	}
	return database.RedisClient.Set(database.RedisCtx, key, jsonData, ttl).Err()
}

func GetHighestBid(auctionID uint, dest interface{}) error {
	key := getHighestBidKey(auctionID)
	data, err := database.RedisClient.Get(database.RedisCtx, key).Result()
	if err != nil {
		return err
	}
	return json.Unmarshal([]byte(data), dest)
}

func getAuctionKey(auctionID uint) string {
	return fmt.Sprintf("auction:%d", auctionID)
}

func getHighestBidKey(auctionID uint) string {
	return fmt.Sprintf("auction:%d:highest_bid", auctionID)
}

