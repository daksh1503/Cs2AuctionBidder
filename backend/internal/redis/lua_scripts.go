package redis

import (
	"fmt"

	"github.com/auctionproject/backend/internal/database"
	"github.com/redis/go-redis/v9"
)

// AtomicBidScript ensures atomic bid placement with validation
// Returns: 1 if bid is accepted, 0 if rejected, error message if rejected
const AtomicBidScript = `
local auction_key = KEYS[1]
local highest_bid_key = KEYS[2]
local new_bid_amount = tonumber(ARGV[1])
local new_bidder_id = ARGV[2]
local min_increment = tonumber(ARGV[3])
local bid_data = ARGV[4]

-- Get current highest bid
local current_bid_data = redis.call('GET', highest_bid_key)
local current_amount = 0

if current_bid_data then
	local current_bid = cjson.decode(current_bid_data)
	current_amount = tonumber(current_bid.amount)
end

-- Validate bid
if new_bid_amount <= current_amount then
	return {0, "Bid must be higher than current highest bid"}
end

if current_amount > 0 and (new_bid_amount - current_amount) < min_increment then
	return {0, "Bid increment too small"}
end

-- Set new highest bid
redis.call('SET', highest_bid_key, bid_data)
redis.call('EXPIRE', highest_bid_key, 3600) -- 1 hour TTL

-- Publish bid event
redis.call('PUBLISH', auction_key .. ':bids', bid_data)

return {1, "Bid accepted"}
`

func ExecuteAtomicBid(auctionID uint, bidAmount int64, bidderID uint, minIncrement int64, bidData string) (bool, string, error) {
	auctionKey := fmt.Sprintf("auction:%d", auctionID)
	highestBidKey := fmt.Sprintf("auction:%d:highest_bid", auctionID)

	script := redis.NewScript(AtomicBidScript)
	result, err := script.Run(database.RedisCtx, database.RedisClient, 
		[]string{auctionKey, highestBidKey},
		bidAmount, fmt.Sprintf("%d", bidderID), minIncrement, bidData).Result()

	if err != nil {
		return false, "", err
	}

	// Result is [status, message]
	res := result.([]interface{})
	status := res[0].(int64)
	message := res[1].(string)

	return status == 1, message, nil
}

