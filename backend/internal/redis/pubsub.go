package redis

import (
	"encoding/json"
	"fmt"

	"github.com/auctionproject/backend/internal/database"
	"github.com/redis/go-redis/v9"
)

type BidEvent struct {
	AuctionID uint   `json:"auction_id"`
	BidderID  uint   `json:"bidder_id"`
	Amount    int64  `json:"amount"`
	Timestamp int64  `json:"timestamp"`
}

func PublishBidEvent(event BidEvent) error {
	channel := getBidChannel(event.AuctionID)
	data, err := json.Marshal(event)
	if err != nil {
		return err
	}
	return database.RedisClient.Publish(database.RedisCtx, channel, data).Err()
}

func SubscribeToAuction(auctionID uint) *redis.PubSub {
	channel := getBidChannel(auctionID)
	return database.RedisClient.Subscribe(database.RedisCtx, channel)
}

func getBidChannel(auctionID uint) string {
	return fmt.Sprintf("auction:%d:bids", auctionID)
}

